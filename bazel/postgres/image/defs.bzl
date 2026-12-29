"""Build-time metadata for the pinned Postgres image."""

def _docker_image_id_impl(ctx):
    archive = ctx.file.archive
    output = ctx.outputs.out
    ctx.actions.run(
        executable = ctx.executable._digest,
        inputs = [archive],
        arguments = [archive.path, output.path],
        outputs = [output],
        mnemonic = "DockerImageID",
        progress_message = "Reading Docker image ID for %{label}",
    )
    return [DefaultInfo(files = depset([output]), runfiles = ctx.runfiles(files = [output]))]

docker_image_id = rule(
    doc = "Write the Docker config digest of a single-image archive.",
    implementation = _docker_image_id_impl,
    attrs = {
        "archive": attr.label(mandatory = True, allow_single_file = [".tar"]),
        "out": attr.output(mandatory = True),
        "_digest": attr.label(
            default = Label("//bazel/postgres/image/digest:digest_bin"),
            executable = True,
            cfg = "exec",
        ),
    },
)
