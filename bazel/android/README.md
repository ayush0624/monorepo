# Android applications

Add directives below the loads and run `bazel run //:autofix`. Repeat
`android_srcs` and `android_jni` to group inputs by feature. Each group
names its APK. Inline sources and `jni=LABEL` still work for small apps.

```starlark
# gazelle:android_apk demo com.example.demo AndroidManifest.xml
# gazelle:android_srcs demo MainActivity.java
# gazelle:android_srcs demo video/Decoder.java video/Frame.java
# gazelle:android_jni demo @my_repo//:libs
# gazelle:android_jvm_test frame_test com.example.demo.video.FrameTest video/Frame.java video/FrameTest.java
```

The package controls the generated resource class. The manifest sets the
application ID, SDK levels and version. Keep one resource tree under `res/`.
List tests only in the JVM directive. These tests run a Java main class with
the repository JDK and can exercise code without Android framework imports.

[Bazel Android rules](https://github.com/bazelbuild/rules_android) compile the
library, package resources, generate DEX and sign the debug APK. The SDK
repository downloads pinned Android archives. Hosts without compatible
Google tools skip Android packaging and can still run host tests.

## Native libraries

JNI inputs must end in `<abi>/lib<name>.so`. Include runtime dependencies for
each ABI. Prebuilt libraries need no NDK. For C++ sources, use `rules_cc` and
a shared library target. `android_shared_library` selects an Android platform
for each ABI before passing the resulting files to the same packager.
The NDK repository renders upstream `rules_android_ndk` templates from a
pinned r27 download. Toolchain registration is separate so host-only tests
can run without downloading the NDK.
