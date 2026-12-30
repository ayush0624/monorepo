"""Android NDK r27 (27.0.12077973) LLVM inputs for native build actions."""

def _ndk(ctx):
    mac = ctx.os.name == "mac os x"
    supported = mac or (ctx.os.name == "linux" and ctx.os.arch in ("x86_64", "amd64"))
    if not supported:
        # Keep labels loadable for incompatible targets on Linux ARM CI.
        ctx.file("bin/clang", "#!/bin/sh\necho 'Unsupported Android NDK host' >&2\nexit 1\n")
        ctx.file("BUILD.bazel", """
package(default_visibility = ["//visibility:public"])
filegroup(name = "clang", srcs = ["bin/clang"])
filegroup(name = "sysroot")
filegroup(name = "tools", srcs = [":clang"])
""")
        return

    host = "darwin" if mac else "linux"
    ctx.download_and_extract(
        url = "https://dl.google.com/android/repository/android-ndk-r27-%s.zip" % host,
        stripPrefix = "android-ndk-r27/toolchains/llvm/prebuilt/%s-x86_64" % host,
        sha256 = "2f2ef00b22fe22c1c9c78fda1b38ea7ffa6528e25eac0b70a92f8cb0093143be" if mac else
                 "2f17eb8bcbfdc40201c0b36e9a70826fcd2524ab7a2a235e2c71186c302da1dc",
    )
    # Preserve the relative layout used by Clang to locate LLD and the sysroot.
    ctx.file("BUILD.bazel", """
package(default_visibility = ["//visibility:public"])

filegroup(name = "clang", srcs = ["bin/clang"])

filegroup(
    name = "sysroot",
    srcs = glob([
        "sysroot/usr/include/**",
        "sysroot/usr/lib/arm-linux-androideabi/**",
        "sysroot/usr/lib/aarch64-linux-android/**",
    ]),
)

filegroup(
    name = "tools",
    srcs = [
        ":clang",
        ":sysroot",
        "bin/clang-18",
        "bin/ld.lld",
        "bin/lld",
    ] + glob([
        "lib/clang/18/include/**",
        "lib/clang/18/lib/linux/**",
        "lib/*.dylib" if %s else "lib/*.so*",
    ]),
)
""" % mac)

android_ndk = repository_rule(implementation = _ndk)
