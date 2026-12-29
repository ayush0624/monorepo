# Android applications

Place Java sources and an Android manifest in a Bazel package. Add a directive
below any loads and run `bazel run //:autofix` to generate the app target.

```starlark
# gazelle:android_apk demo com.example.demo AndroidManifest.xml MainActivity.java
```

The first argument names the target. The Java package controls the generated
resource class. The manifest sets the application ID, SDK levels and version.
List additional Java files after the activity. Resources under `res/` are
included automatically. Keep one resource tree per package.

[Bazel Android rules](https://github.com/bazelbuild/rules_android) compile the
library, package resources, generate DEX and sign the debug APK. The SDK
repository downloads pinned Android archives and uses the upstream repository
template so a system SDK is unnecessary. On hosts without Google build tools
the Android targets and their consumers are incompatible. Portable tests can
still run independently.

For prebuilt native libraries, append `jni=@my_repo//:libs` to the directive.
Each input must have the path suffix `<abi>/lib<name>.so`. Include the runtime
dependencies for each ABI. Bazel packages these through the same native ZIP
provider as `aar_import`, without compiling native code or requiring an NDK.
