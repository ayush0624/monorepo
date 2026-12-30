"""Lazy Android C++ toolchains backed by the Bazel-managed NDK r27."""

_SHA256 = {
    "darwin": "2f2ef00b22fe22c1c9c78fda1b38ea7ffa6528e25eac0b70a92f8cb0093143be",
    "linux": "2f17eb8bcbfdc40201c0b36e9a70826fcd2524ab7a2a235e2c71186c302da1dc",
}

def _host(ctx):
    if ctx.os.name == "mac os x":
        return "darwin"
    if ctx.os.name == "linux" and ctx.os.arch in ("x86_64", "amd64"):
        return "linux"
    return None

def _ndk(ctx):
    host = _host(ctx)
    if not host:
        fail("The Android NDK requires macOS or x86-64 Linux")
    ctx.download_and_extract(
        url = "https://dl.google.com/android/repository/android-ndk-r27-%s.zip" % host,
        stripPrefix = "android-ndk-r27/toolchains/llvm/prebuilt/%s-x86_64" % host,
        output = "llvm",
        sha256 = _SHA256[host],
    )

    # rules_android_ndk 0.1.5 expects an installed NDK. Render the same
    # toolchains from the pinned archive without probing a host clang.
    ctx.file("BUILD.bazel", 'exports_files(["target_systems.bzl"])\n')
    values = {
        "{api_level}": str(ctx.attr.api_level),
        "{clang_resource_directory}": "lib/clang/18",
        "{executable_extension}": "",
        "{repository_name}": Label("@rules_android_ndk//:BUILD").workspace_name,
        "{sysroot_directory}": "llvm/sysroot",
    }
    for output, template in {
        "target_systems.bzl": "target_systems.bzl.tpl",
        "llvm/BUILD.bazel": "BUILD.ndk_clang.tpl",
        "llvm/sysroot/BUILD.bazel": "BUILD.ndk_sysroot.tpl",
    }.items():
        ctx.template(output, Label("@rules_android_ndk//:" + template), values, executable = False)

android_ndk = repository_rule(
    implementation = _ndk,
    attrs = {"api_level": attr.int(mandatory = True)},
)

def _toolchains(ctx):
    # Bazel loads all registered declarations during resolution. Keep this
    # repository tiny so only Android builds download the NDK.
    if not _host(ctx):
        ctx.file("BUILD.bazel", "")
        return
    ctx.file("BUILD.bazel", """
[toolchain(
    name = cpu,
    target_compatible_with = ["@platforms//os:android", "@platforms//cpu:" + cpu],
    toolchain = "@androidndk//llvm:cc_toolchain_" + triple,
    toolchain_type = "@bazel_tools//tools/cpp:toolchain_type",
) for cpu, triple in {
    "armv7": "arm-linux-androideabi",
    "aarch64": "aarch64-linux-android",
}.items()]
""")

android_ndk_toolchains = repository_rule(implementation = _toolchains)
