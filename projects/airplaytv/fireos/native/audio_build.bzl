"""Compile only the upstream JNI and audio sources, using the matching published ABI."""

load("@rules_cc//cc:defs.bzl", "cc_binary")
load("//bazel/android:defs.bzl", "android_shared_library")

def audio_bridge(name):
    native.config_setting(name = "armv7", constraint_values = ["@platforms//cpu:armv7"])
    native.config_setting(name = "arm64", constraint_values = ["@platforms//cpu:aarch64"])
    cc_binary(
        name = "libairplay_audio.so",
        srcs = native.glob([
            "server/app/src/main/cpp/*.h",
            "server/app/src/main/cpp/native_bridge.cpp",
            "server/app/src/main/cpp/audio_engine.cpp",
            "server/app/src/main/cpp/android_raop_callbacks.c",
            "ux/lib/**/*.h",
            "ffmpeg/libavcodec/*.h",
            "ffmpeg/libavutil/*.h",
            "prefab/modules/oboe/include/**/*.h",
            "config/libavutil/avconfig.h",
        ]) + select({
            ":" + cpu: [
                "@airplay_engine//:lib/%s/lib%s.so" % (abi, lib)
                for lib in ["airplay_native", "oboe", "c++_shared"]
            ]
            for cpu, abi in {"armv7": "armeabi-v7a", "arm64": "arm64-v8a"}.items()
        }),
        deps = ["@//projects/airplaytv/fireos/native/timeline:timeline"],
        includes = ["ux/lib", "config", "ffmpeg", "prefab/modules/oboe/include"],
        copts = ["-O2", "-fvisibility=hidden"],
        conlyopts = ["-std=c17"],
        cxxopts = ["-std=c++17", "-fvisibility-inlines-hidden"],
        local_defines = ["ANDROID", "__STDC_CONSTANT_MACROS", "PLIST_210", "TARGET_RT_LITTLE_ENDIAN=1"],
        additional_linker_inputs = ["exports.map"],
        linkshared = True,
        linkopts = [
            "-nostdlib++",
            "-lmediandk",
            "-llog",
            "-landroid",
            "-lm",
            "-Wl,-Bsymbolic,-z,defs,-z,max-page-size=16384,-soname,libairplay_audio.so",
            "-Wl,--version-script=$(location exports.map)",
        ],
    )
    android_shared_library(
        name = name,
        library = ":libairplay_audio.so",
        abis = ["armeabi-v7a", "arm64-v8a"],
        visibility = ["//visibility:public"],
    )
