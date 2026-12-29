# AirPlayTV

This first build verifies installation and updates on Fire OS 6 or newer. It has
no network permissions and does not receive AirPlay yet.

## Deploy from macOS or x86-64 Linux

Bazel builds the receiver APK and supplies `adb`. Put your Mac and Fire TV
on the same trusted network. Under **Settings → My Fire TV → About → Network**,
find the TV's IPv4 address. Enable **Developer Options → ADB Debugging**. If
Developer Options is hidden, press Select seven times on the device name in About.

From the monorepo root, substitute the TV's IP.

```sh
bazel run //projects/airplaytv/deploy -- --ip 192.168.1.42
```

Approve the debugging prompt on the TV. The installer checks Android API level
and native library compatibility before installing and launching the test app.
Check for **AirPlayTV installed**, build 0.3, the model and API level. Press
Back and repeat the command to check in-place updates. Turn off ADB debugging
when finished.

## Build and test

Bazel supplies the JDK, SDK, signer and ADB. Fresh installs use the default
`rules_android` debug signature. If build 0.1 created a local key at
`~/.android/airplaytv-debug.p12`, the deploy command signs a temporary copy
with that key so the TV can update in place. Keep the key on this Mac.
Use this package only for development.

```sh
bazel build //projects/airplaytv/fireos:receiver
bazel run //projects/airplaytv/deploy -- --check
bazel test //projects/airplaytv/... //bazel/android/...
```

Linux ARM64 CI runs the Go and Gazelle tests. Google's Linux packaging tools
require x86-64, so Bazel skips the APK and its deploy binary on that host.

## Platform boundary

Keep one project and one deploy command. The Fire OS package owns Android
lifecycle and ADB. Before adding a second package, [check Vega support](vega/README.md)
for the same native receiver, networking and frame timing. An APK cannot run on Vega.

## Artwork

The launcher and TV banner use PNGs for compatibility with older launchers.
After editing the SVG sources, run this from `projects/airplaytv` with librsvg.

```sh
rsvg-convert -w 96 artwork/icon.svg -o fireos/res/mipmap-xhdpi/ic_launcher.png
rsvg-convert -w 192 artwork/icon.svg -o fireos/res/mipmap-xxxhdpi/ic_launcher.png
rsvg-convert -w 320 artwork/banner.svg -o fireos/res/drawable-xhdpi/banner.png
```
