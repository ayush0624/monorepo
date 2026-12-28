"""Expose pinned host executables from third-party release archives."""

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_archive")

def _binaries(ctx):
    os = {"mac os x": "darwin"}.get(ctx.os.name, ctx.os.name)
    arch = {"aarch64": "arm64", "x86_64": "amd64"}.get(ctx.os.arch, ctx.os.arch)
    platform = os + "-" + arch
    lock = json.decode(ctx.read(Label("//bazel:binaries.lock.json")))
    for name, tool in lock.items():
        asset = tool["platforms"].get(platform)
        if not asset:
            fail("Missing %s release for %s in binaries.lock.json" % (name, platform))
        digest = asset["sha256"]
        if len(digest) != 64:
            fail("Expected SHA-256 for %s on %s" % (name, platform))
        http_archive(
            name = name,
            urls = [tool["url"].format(version = tool["version"], file = asset["file"])],
            sha256 = digest,
            strip_prefix = tool.get("strip_prefix", ""),
            build_file_content = "exports_files(%s)" % json.encode([tool["binary"]]),
        )

binaries = module_extension(
    implementation = _binaries,
    os_dependent = True,
    arch_dependent = True,
)
