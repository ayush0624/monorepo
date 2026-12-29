"""Expose a single Java application target to Gazelle."""

load("@androidsdk//:host.bzl", "SUPPORTED")
load("@rules_android//android:rules.bzl", "android_binary", "android_library")
load("@rules_android//providers:providers.bzl", "AndroidNativeLibsInfo")
load("@rules_cc//cc/common:cc_info.bzl", "CcInfo")

def android_apk(name, custom_package, manifest, srcs, jni = [], visibility = None, **kwargs):
    compatible = [] if SUPPORTED else ["@platforms//:incompatible"]
    android_library(
        name = name + "_lib",
        custom_package = custom_package,
        srcs = srcs,
        resource_files = native.glob(["res/**"], allow_empty = True),
        manifest = manifest,
        target_compatible_with = compatible,
    )
    deps = []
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
        deps = [":" + name + "_lib"] + deps,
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
