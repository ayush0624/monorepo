"""Expose a single Java application target to Gazelle."""

load("@androidsdk//:host.bzl", "SUPPORTED")
load("@rules_android//android:rules.bzl", "android_binary", "android_library")

def android_apk(name, custom_package, manifest, srcs, visibility = None, **kwargs):
    compatible = [] if SUPPORTED else ["@platforms//:incompatible"]
    android_library(
        name = name + "_lib",
        custom_package = custom_package,
        srcs = srcs,
        resource_files = native.glob(["res/**"], allow_empty = True),
        manifest = manifest,
        target_compatible_with = compatible,
    )
    android_binary(
        name = name,
        custom_package = custom_package,
        manifest = manifest,
        deps = [":" + name + "_lib"],
        target_compatible_with = compatible,
        visibility = visibility,
        **kwargs
    )
