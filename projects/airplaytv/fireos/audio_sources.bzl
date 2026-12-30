"""Source and headers matching the Android AirPlay Server v0.0.36 binary."""

def _sources(ctx):
    for folder, repo, commit, sha in [
        ("server", "jqssun/android-airplay-server", "a46cca0a6a1274e9e33c0e750f0f1c1eb1d881ea", "413372e8d7681955b28bb1a1bc29a1631aef4bf1ef94f66cc878b7b03e5b7e44"),
        ("ux", "FDH2/UxPlay", "df67c212a433cf6dda3676dd40c097900d24e645", "168de53ed688f87c4022d79357ce91f9608ad5c53236bff95134d19b88efeb3f"),
        ("ffmpeg", "FFmpeg/FFmpeg", "38b88335f99e76ed89ff3c93f877fdefce736c13", "2ae7e42343cfffb811d15cfe98b6d005f082595fcdf034d30a4ff90cfed9f9c6"),
    ]:
        ctx.download_and_extract(
            url = "https://codeload.github.com/%s/tar.gz/%s" % (repo, commit),
            type = "tar.gz",
            stripPrefix = repo.split("/")[1] + "-" + commit,
            output = folder,
            sha256 = sha,
        )
    ctx.download_and_extract(
        url = "https://dl.google.com/dl/android/maven2/com/google/oboe/oboe/1.9.3/oboe-1.9.3.aar",
        type = "zip",
        sha256 = "5125d71f037e187c61d1b214eff9422723496d78136552fe90198f9077e0ae3b",
    )

    # Only compile the JNI and audio layer. The protocol and FFmpeg libraries
    # come from the published APK. Match the upstream callback ABI exactly.
    ctx.patch(Label("//projects/airplaytv/fireos:callbacks.patch"), strip = 1)
    ctx.patch(Label("//projects/airplaytv/fireos:timeline.patch"), strip = 1)
    ctx.file("server/app/src/main/cpp/catchup.h", ctx.read(Label("//projects/airplaytv/fireos:catchup.h")))
    ctx.file("config/libavutil/avconfig.h", "#define AV_HAVE_BIGENDIAN 0\n#define AV_HAVE_FAST_UNALIGNED 1\n")
    # Give our JNI entry points unique names alongside the bundled originals.
    bridge = "server/app/src/main/cpp/native_bridge.cpp"
    ctx.file(bridge, ctx.read(bridge).replace("Java_io_github_jqssun_airplay_bridge_NativeBridge_", "Java_com_ayush0624_airplaytv_NativeBridge_"))
    ctx.file("exports.map", "{ global: Java_com_ayush0624_airplaytv_NativeBridge_*; local: *; };\n")
    ctx.file("catchup_test.cc", ctx.read(Label("//projects/airplaytv/fireos:catchup_test.cc")))
    ctx.file("BUILD.bazel", """
load("@rules_cc//cc:cc_test.bzl", "cc_test")
load("@//projects/airplaytv/fireos:audio_build.bzl", "audio_bridge")

audio_bridge(
    name = "bridge",
    srcs = glob([
        "server/app/src/main/cpp/*.h",
        "server/app/src/main/cpp/native_bridge.cpp",
        "server/app/src/main/cpp/audio_engine.cpp",
        "server/app/src/main/cpp/android_raop_callbacks.c",
        "ux/lib/**/*.h",
        "ffmpeg/libavcodec/*.h",
        "ffmpeg/libavutil/*.h",
        "prefab/modules/oboe/include/**/*.h",
        "config/libavutil/avconfig.h",
        "exports.map",
    ]),
    libs = "@airplay_engine//:receiver",
    visibility = ["//visibility:public"],
)

cc_test(
    name = "catchup_test",
    srcs = [
        "catchup_test.cc",
        "server/app/src/main/cpp/audio_time.h",
        "server/app/src/main/cpp/catchup.h",
        "server/app/src/main/cpp/timeline_buffer.h",
    ],
    includes = ["server/app/src/main/cpp"],
    copts = ["-std=c++17"],
)
""")

airplay_audio = repository_rule(implementation = _sources)
