"""Pinned Android host tools, fetched only on supported build hosts."""

_JDK = {
    "aarch64_mac": "2a88ccb044a8fb00957be93245da6357c11b55717511509d147cbcc5d93b2109",
    "x64_mac": "63a1469b52a8063a9f70e539f815093f3a33ef71e6f901b5f43545dbe4e72858",
    "x64_linux": "0b0ac5eab6db6abaec68c9913bcddb31321e5da411c45073d520d9c125e6f7b4",
}

def _sdk(ctx):
    mac = ctx.os.name == "mac os x"
    arch = {"arm64": "aarch64", "x86_64": "x64", "amd64": "x64"}.get(ctx.os.arch, ctx.os.arch)
    host = arch + "_" + ("mac" if mac else ctx.os.name)
    ctx.file("host.bzl", "SUPPORTED = %s\n" % (host in _JDK))
    ctx.file("BUILD.bazel", 'exports_files(["tools", "tools/sdk/platform-tools/adb"])\n')
    if host not in _JDK:
        # Google ships x86-64 Linux build tools. Keep portable tests available on ARM CI.
        return
    for path, archive, prefix, checksum in [
        (
            "platforms/android-36",
            "platform-36_r02.zip",
            "android-36",
            "37607369a28c5b640b3a7998868d45898ebcb777565a0e85f9acf36f29631d2e",
        ),
        (
            "build-tools/35.0.0",
            "build-tools_r35_macosx.zip" if mac else "build-tools_r35_linux.zip",
            "android-15",
            "530cdbd1ec315e1477624d7ed2f0f2962108d69f36eddba5894cef9ea2cedb48" if mac else
            "bd3a4966912eb8b30ed0d00b0cda6b6543b949d5ffe00bea54c04c81e1561d88",
        ),
        (
            "platform-tools",
            "platform-tools_r37.0.4-darwin.zip" if mac else "platform-tools_r37.0.4-linux.zip",
            "platform-tools",
            "afc79bd65189cd57bbd55ee86cecbf5ceac7df986eb44c089fe20b2797112045" if mac else
            "dc3b78d8707b2163a510bc6a4715315e7735df71282d5112544fceeb96ad9ec8",
        ),
    ]:
        ctx.download_and_extract(
            url = "https://dl.google.com/android/repository/" + archive,
            output = "tools/sdk/" + path,
            stripPrefix = prefix,
            sha256 = checksum,
        )
    ctx.download_and_extract(
        url = "https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/OpenJDK17U-jdk_" + host + "_hotspot_17.0.21.1_2.tar.gz",
        sha256 = _JDK[host],
        stripPrefix = "jdk-17.0.21.1+2" + ("/Contents/Home" if mac else ""),
        output = "tools/jdk",
    )

android_sdk = repository_rule(implementation = _sdk)
