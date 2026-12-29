"""Pin SDK inputs and let rules_android generate the SDK targets and toolchains."""

def _sdk(ctx):
    mac = ctx.os.name == "mac os x"
    supported = mac or (ctx.os.name == "linux" and ctx.os.arch in ("x86_64", "amd64"))
    ctx.file("host.bzl", "SUPPORTED = %s\n" % supported)
    if not supported:
        # Google ships only x86-64 Linux tools. Allow portable tests on ARM CI.
        empty = ctx.read(Label("@rules_android//rules/android_sdk_repository:empty.template.bzl"))
        ctx.file("BUILD.bazel", empty + '\nexports_files(["platform-tools/adb", "apksigner"])\n')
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
            output = path,
            stripPrefix = prefix,
            sha256 = checksum,
        )
    ctx.template(
        "BUILD.bazel",
        Label("@rules_android//rules/android_sdk_repository:template.bzl"),
        substitutions = {
            "__repository_name__": ctx.name,
            "__build_tools_version__": "35.0.0",
            "__build_tools_directory__": "35.0.0",
            "__api_levels__": '"36"',
            "__default_api_level__": "36",
            "__system_image_dirs__": "",
        },
    )

android_sdk = repository_rule(implementation = _sdk)
