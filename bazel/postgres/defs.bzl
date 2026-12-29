"""Bazel integration for project-owned SQLAlchemy models and Alembic revisions."""

load("@rules_python//python:defs.bzl", "py_binary", "py_library", "py_test")
load("@rules_python//python:py_info.bzl", "PyInfo")

PostgresDatabaseInfo = provider(
    doc = "A schema and its private upgrade program for devservers.",
    fields = {
        "label": "Database target label.",
        "executable": "Migration executable file.",
        "runfiles": "Runfiles needed to run the migration executable.",
    },
)

def empty_migrations(name):
    """Provide a Python library until Gazelle discovers the first revision."""
    py_library(name = name, visibility = ["//:__subpackages__"])

def _database_impl(ctx):
    executable = ctx.executable.migrator
    runfiles = ctx.attr.migrator[DefaultInfo].default_runfiles
    return [
        DefaultInfo(files = depset([executable]), runfiles = runfiles),
        PostgresDatabaseInfo(label = ctx.label, executable = executable, runfiles = runfiles),
    ]

_database = rule(
    implementation = _database_impl,
    attrs = {"migrator": attr.label(mandatory = True, executable = True, cfg = "target")},
    provides = [PostgresDatabaseInfo],
)

def _models_module(models):
    entries = [
        src.short_path
        for src in models[PyInfo].direct_original_sources.to_list()
        if src.basename == "models.py"
    ]
    if len(entries) != 1:
        fail("%s must declare exactly one models.py entry module" % models.label)
    return entries[0].removesuffix(".py").replace("/", ".")

def _schema_impl(ctx):
    output = ctx.actions.declare_file(ctx.label.name + ".sql")
    ctx.actions.run(
        executable = ctx.executable.compiler,
        arguments = [_models_module(ctx.attr.models), output.path],
        outputs = [output],
        mnemonic = "PostgresSchema",
        progress_message = "Compiling PostgreSQL schema %{label}",
        env = {"PYTHONHASHSEED": "0"},
    )
    return [DefaultInfo(files = depset([output]), runfiles = ctx.runfiles(files = [output]))]

_schema = rule(
    implementation = _schema_impl,
    attrs = {
        "compiler": attr.label(mandatory = True, executable = True, cfg = "exec"),
        "models": attr.label(mandatory = True, providers = [PyInfo], cfg = "exec"),
    },
)

def _manifest_impl(ctx):
    migrations = ctx.attr.migrations
    # Only direct sources are revisions. Transitive libraries may contain unrelated Python.
    sources = migrations[PyInfo].direct_original_sources.to_list()
    output = ctx.actions.declare_file(ctx.label.name + ".json")
    ctx.actions.write(output, json.encode({
        "models": _models_module(ctx.attr.models),
        "migrations": migrations.label.package,
        "revisions": sorted(["monorepo/" + src.short_path for src in sources]),
    }))
    return [DefaultInfo(files = depset([output]), runfiles = ctx.runfiles(files = [output] + sources))]

_manifest = rule(
    implementation = _manifest_impl,
    attrs = {
        "migrations": attr.label(mandatory = True, providers = [PyInfo]),
        "models": attr.label(mandatory = True, providers = [PyInfo]),
    },
)

def postgres_database(name, models, migrations, visibility = ["//:__subpackages__"]):
    """Declare a database provider, SQL schema, revision generator, and schema check.

    Args:
        name: Database target name.
        models: Python library with a models.py module exposing Base.metadata.
        migrations: Python library containing only committed revision sources.
        visibility: Visibility of the public targets.
    """
    compiler = "_" + name + "_compiler"
    py_binary(
        name = compiler,
        main_module = "bazel.postgres.ddl",
        deps = [models, "//bazel/postgres/ddl:ddl_bin"],
        visibility = ["//visibility:private"],
    )
    _schema(
        name = name + ".schema",
        compiler = ":" + compiler,
        models = models,
        visibility = visibility,
    )

    manifest = "_" + name + "_manifest"
    _manifest(
        name = manifest,
        migrations = migrations,
        models = models,
        visibility = ["//visibility:private"],
    )
    manifest_path = "/".join([part for part in ["monorepo", native.package_name(), manifest + ".json"] if part])
    migrator = "_" + name + "_upgrade"
    for command in ["upgrade", "check", "generate"]:
        upgrade = command == "upgrade"
        executable = py_test if command == "check" else py_binary
        executable(
            name = migrator if upgrade else name + "." + command,
            main_module = "bazel.postgres.migrations.cli",
            # Direct launches bypass Bazel's args. Bind the operation and manifest
            # to this Python launcher even when several databases share runfiles.
            interpreter_args = ["-Xpostgres=" + command + ":" + manifest_path],
            data = [":" + manifest] + ([":" + name + ".schema"] if command == "check" else []),
            args = ["$(rlocationpath :%s.schema)" % name] if command == "check" else [],
            deps = [migrations, "//bazel/postgres/migrations/cli:cli_bin"] + ([] if upgrade else [models]),
            visibility = ["//visibility:private"] if upgrade else visibility,
        )

    _database(
        name = name,
        migrator = ":" + migrator,
        visibility = visibility,
    )
