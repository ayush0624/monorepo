# Android applications

Use the upstream JVM Gazelle extension to generate `java_library` and
`java_test` targets for JVM code. Declare the APK packaging target in the application
BUILD file. Its `deps` should include the entry point library. The manifest
sets the application ID, SDK levels and version. Put resources under `res/`.

Set `# gazelle:java_test_mode file` at the app root. In the Android-specific
subtree, map JVM library generation to the Android rule. Keep pure Java
packages outside that subtree so CI can run their tests without an SDK.

```starlark
# gazelle:map_kind java_library android_library //bazel/android:defs.bzl
# gazelle:resolve_regexp java ^android[.] @androidsdk//:sdk
```

For a package with local tests, put `# gazelle:java_module_granularity module`
in that package's BUILD file. Put JUnit classes in its `test/` directory with
the same Java package declaration. Run `bazel run //:autofix` to infer the
sources and dependencies. The app and tests share the production library.
The Android wrapper leaves the framework classpath to the SDK toolchain.
Only Android targets require platform tools.

Use `rules_jvm_external` for Maven dependencies. After changing artifacts in
`MODULE.bazel`, run `REPIN=1 bazel run @jvm_deps//:pin` and rerun autofix.

[Bazel Android rules](https://github.com/bazelbuild/rules_android) package
resources, generate DEX and sign the debug APK. Hosts without Google's
packaging binaries can still build Java libraries and run JVM tests.

## Native libraries

JNI inputs must end in `<abi>/lib<name>.so`. Include runtime dependencies for
each ABI. Prebuilt libraries need no NDK. For C++ sources, use `rules_cc` and
a shared library target. `android_shared_library` selects an Android platform
for each ABI before passing the resulting files to the same packager.
The NDK repository renders upstream `rules_android_ndk` templates from a
pinned r27 download. Toolchain registration is separate so host-only tests
can run without downloading the NDK.
