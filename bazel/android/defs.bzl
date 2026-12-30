"""Package Java libraries, Android resources and native shared objects."""

load("@androidsdk//:host.bzl", "SUPPORTED")
load("@rules_android//android:rules.bzl", "android_binary", _android_library = "android_library")
load("@rules_android//providers:providers.bzl", "AndroidNativeLibsInfo")
load("@rules_cc//cc/common:cc_info.bzl", "CcInfo")

def android_library(name, deps = [], **kwargs):
    """Use the Android SDK only on hosts that can run its build tools."""
    _android_library(
        # Gazelle resolves android.* to the SDK. rules_android already puts
        # it on the boot classpath through its Android toolchain.
        deps = [dep for dep in deps if dep != "@androidsdk//:sdk"],
        name = name,
        target_compatible_with = [] if SUPPORTED else ["@platforms//:incompatible"],
        **kwargs
    )

def android_apk(name, custom_package, manifest, deps, jni = [], visibility = None, **kwargs):
    compatible = [] if SUPPORTED else ["@platforms//:incompatible"]
    deps = list(deps)
    if jni:
        _jni_archive(
            name = name + "_jni",
            libs = jni,
            target_compatible_with = compatible,
        )
        deps.append(":" + name + "_jni")
    android_binary(
        name = name,
        custom_package = custom_package,
        manifest = manifest,
        deps = deps,
        resource_files = native.glob(["res/**"], allow_empty = True),
        target_compatible_with = compatible,
        visibility = visibility,
        **kwargs
    )

def _jni_archive_impl(ctx):
    # Supply the same lib/<abi>/*.so ZIP as aar_import without requiring
    # an Android C++ toolchain to link already-built libraries.
    archive = ctx.actions.declare_file(ctx.label.name + ".zip")
    entries = {}
    for lib in ctx.files.libs:
        abi = lib.dirname.split("/")[-1]
        path = "lib/%s/%s" % (abi, lib.basename)
        if not lib.basename.endswith(".so") or path in entries:
            fail("Invalid or duplicate JNI library: " + path)
        entries[path] = lib.path
    ctx.actions.run(
        executable = ctx.executable._zipper,
        inputs = ctx.files.libs,
        outputs = [archive],
        arguments = ["c", archive.path] + [path + "=" + entries[path] for path in sorted(entries)],
    )
    return [CcInfo(), AndroidNativeLibsInfo(native_libs = depset([archive]))]

_jni_archive = rule(
    implementation = _jni_archive_impl,
    attrs = {
        "libs": attr.label_list(allow_files = [".so"]),
        "_zipper": attr.label(default = "@bazel_tools//tools/zip:zipper", executable = True, cfg = "exec"),
    },
)

def _abi_platforms_impl(_settings, attr):
    return {
        abi: {"//command_line_option:platforms": str(Label("@rules_android//:" + abi))}
        for abi in attr.abis
    }

_abi_platforms = transition(
    implementation = _abi_platforms_impl,
    inputs = [],
    outputs = ["//command_line_option:platforms"],
)

def _android_shared_library_impl(ctx):
    files = []
    for abi, target in ctx.split_attr.library.items():
        library = target[DefaultInfo].files.to_list()
        if len(library) != 1 or not library[0].basename.endswith(".so"):
            fail("Expected a single shared library for %s" % abi)
        output = ctx.actions.declare_file(ctx.label.name + "/" + abi + "/" + library[0].basename)
        ctx.actions.symlink(output = output, target_file = library[0])
        files.append(output)
    return [DefaultInfo(files = depset(files))]

android_shared_library = rule(
    doc = "Build a rules_cc shared library for each requested Android ABI.",
    implementation = _android_shared_library_impl,
    attrs = {
        "library": attr.label(mandatory = True, cfg = _abi_platforms),
        "abis": attr.string_list(mandatory = True, allow_empty = False),
        "_allowlist_function_transition": attr.label(
            default = "@bazel_tools//tools/allowlists/function_transition_allowlist",
        ),
    },
)
