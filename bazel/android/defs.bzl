"""Build and locally sign a small Java-only Android app for development."""

load("@android_host_sdk//:host.bzl", "SUPPORTED")

def _apk(ctx):
    apk = ctx.actions.declare_file(ctx.label.name + ".apk")
    ctx.actions.run_shell(
        inputs = ctx.files.srcs + [ctx.file.manifest, ctx.file._tools],
        outputs = [apk],
        arguments = [ctx.file._tools.path, apk.path, ctx.file.manifest.path] + [f.path for f in ctx.files.srcs],
        mnemonic = "AndroidDebugApk",
        # Debug signing identity belongs to the local user. Never share signed outputs.
        execution_requirements = {"local": "1", "no-remote": "1"},
        command = """
set -euo pipefail
export JAVA_HOME="$PWD/$1/jdk"
sdk="$PWD/$1/sdk"
tools="$sdk/build-tools/35.0.0"
android="$sdk/platforms/android-36/android.jar"
apk="$2"
manifest="$3"
shift 3
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
"$JAVA_HOME/bin/javac" -source 8 -target 8 -bootclasspath "$android" -d "$tmp/classes" "$@"
"$JAVA_HOME/bin/jar" cf "$tmp/classes.jar" -C "$tmp/classes" .
"$tools/d8" --min-api 25 --lib "$android" --output "$tmp" "$tmp/classes.jar"
"$tools/aapt2" link -I "$android" --manifest "$manifest" -o "$tmp/base.apk"
"$JAVA_HOME/bin/jar" uf "$tmp/base.apk" -C "$tmp" classes.dex
"$tools/zipalign" -f 4 "$tmp/base.apk" "$tmp/aligned.apk"
key=~/.android/airplaytv-debug.p12
if [[ ! -f "$key" ]]; then
    (umask 077
     mkdir -p "$(dirname "$key")"
     "$JAVA_HOME/bin/keytool" -genkeypair -keystore "$key" -storepass android \
        -alias debug -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=Android Debug")
fi
"$tools/apksigner" sign --ks "$key" --ks-pass pass:android --v4-signing-enabled false --out "$apk" "$tmp/aligned.apk"
"$tools/apksigner" verify --min-sdk-version 25 "$apk"
""",
    )
    return [DefaultInfo(files = depset([apk]), runfiles = ctx.runfiles(files = [apk]))]

_android_apk = rule(
    implementation = _apk,
    attrs = {
        "manifest": attr.label(allow_single_file = [".xml"], mandatory = True),
        "srcs": attr.label_list(allow_files = [".java"], mandatory = True),
        "_tools": attr.label(default = "@android_host_sdk//:tools", allow_single_file = True),
    },
)

def android_apk(name, **kwargs):
    _android_apk(
        name = name,
        target_compatible_with = [] if SUPPORTED else ["@platforms//:incompatible"],
        **kwargs
    )
