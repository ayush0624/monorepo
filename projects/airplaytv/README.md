# AirPlayTV

Build 0.4.11 receives AirPlay screen mirroring while the app is open on Fire OS.
It requests H.264 at up to 1080p60 with audio and on-screen PIN pairing.
Actual frame rate depends on the sender, network and decoder. Direct video
handoff and protected playback are outside this test.
The app tries TCP ports 7000 through 7009 and advertises the bound port over
Bonjour. No port configuration is needed on the sender.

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
and native library compatibility before installing and launching AirPlayTV.
Turn off ADB debugging when finished.

## Test screen mirroring

While mirroring, press **Select** on the Fire TV remote to open picture controls.

- Press **Left** to shrink the image until all four turquoise edges are visible.
  **Right** enlarges the picture. Keep the largest size that fits, ideally 100%
  with TV overscan disabled. The adjustment keeps the aspect ratio and does
  not change the negotiated stream resolution.
- **Select** saves the picture size on this stick. **Back** cancels the preview.
  Reconnect and verify the size is retained. Fast timing is always enabled.

For lip sync, play a talking-head video for 15 seconds. Pause for 10 seconds,
resume and compare with the opening segment. Repeat with a short pause, then
disconnect and confirm sound stops. While mirroring, the receiver keeps audio
output open across pauses. AirPlayTV logs software buffer levels at pause,
resume, 1.5 seconds into playback and every second while playing. Expect
`cushionMs=90` throughout. Compare `backlogMs` before and after resuming and
check whether underruns increase during continuous playback. The cushion is a
prebuffer target, not a hard queue limit or a measurement of speaker latency.

When queued audio exceeds twice the cushion, the native output callback
shortens near-silent blocks and overlaps matching stereo waveforms to speed
up audible material. It keeps the output open. A long burst of speech can
take several seconds to drain. The eight-second ring limits memory use and
can still overflow. Watch for rising `adjustedCallbacks` as `backlogMs` falls.
`drops` includes short writes and late packets. `silenceGaps` counts timestamp
gaps filled by the engine. Neither measures audible silence at the speaker.
Allow 20 seconds of playback after each resume.

After an underrun, a burst starting over 350 ms late can trigger one
crossfade. The decoder must first see continuous timestamps catch up to
110–150 ms ahead of the TV clock. With at least 500 ms still queued at that
point, the output callback skips stale audio, retains at least 160 ms and
blends the old and new waveforms for 8 ms. This can skip words. It does not
stop the output or insert silence. Missing timestamps, smaller queues or a
burst still behind real time use gradual catch-up. `resyncMs` is cumulative
audio skipped this way. Listen for gaps or lost speech and check whether the
counter rises when the lag clears.

Compare successive samples of the cumulative packet, decoded frame and output
request counters. Both frame counts use 44.1 kHz, including output requests
during silence. A jump in packets and decoded frames together suggests a
burst upstream of decoding. A stalled decoder can hold packets while decoded
frames stop advancing. Packet age compares the latest local presentation
timestamp with the TV clock. A negative age means future presentation.
The latest packet may be stale while paused.

MirrorDecoder logs mean and maximum receiver processing time in microseconds
from input handling through surface submission, matched by frame timestamp.
These measurements exclude capture, networking and the TV display pipeline.

1. Leave AirPlayTV open. Wait for the receiver name and Screen Mirroring
   instructions to appear over the mountain landscape.
2. On a Mac on the same LAN, open Control Center → Screen Mirroring and choose
   the displayed name. Select mirroring if macOS offers an extended display.
   Enter the code shown on the TV if prompted. Quick connections go directly
   to the first frame. A connecting message appears after 450 ms if needed.
3. Move a window, then play a 1080p60 clip in a browser for a minute.
   Check motion, TV sound and lip sync. Use screen mirroring throughout.
   The YouTube Cast button uses a different path.
4. Stop mirroring in Control Center. The landscape should return. Reconnect
   without restarting the app, then disconnect again.
5. Repeat from iPhone Control Center → Screen Mirroring. Rotate a locally
   recorded video between portrait and landscape and check the proportions.
6. Press Back on the Fire TV remote. The receiver should disappear from
   discovery after the sender refreshes its list.

If the receiver is missing, check for guest Wi-Fi isolation or a VPN blocking
local discovery. On macOS, `dns-sd -B _airplay._tcp local.` should list the
receiver while the app is open. Press Ctrl-C to finish. For performance checks,
the MirrorDecoder log reports elapsed time, frames received, frames decoded,
frames sent to the surface and skipped pictures. Compare two samples during
continuous motion to estimate throughput. Surface submissions do not measure
physical display refresh or end-to-end latency.

## Check the HDMI audio route

On the tested Fire OS 6 stick, Oboe converted 44.1 kHz stereo to 48 kHz before
the Android mixer. The primary HDMI output reported `FastMixer not initialized`
and a 768-frame HAL buffer at 48 kHz. The receiver requests low latency and
allows the normal mixer fallback. Keep the native rate supplied by AudioManager
when changing devices. The rate printed by the outer Oboe stream can differ
from the rate of the actual Android track.

To verify another stick, compare the OboeAudio conversion log with the active
track and output thread in `adb shell dumpsys media.audio_flinger`. Check during
playback. [Android fast-track admission](https://source.android.com/docs/core/audio/latency/design)
requires a fast mixer on the selected output. Matching the output rate alone
does not enable one.

## Native receiver

Bazel pins the [Android AirPlay Server v0.0.36 release](https://github.com/jqssun/android-airplay-server/releases/tag/v0.0.36)
and packages its UxPlay-based JNI engine and runtime libraries for ARMv7 and
ARM64. The upstream UI, manifest and application classes are excluded.
See the [exact upstream source](https://github.com/jqssun/android-airplay-server/tree/a46cca0a6a1274e9e33c0e750f0f1c1eb1d881ea)
and [GPLv3 license](https://github.com/jqssun/android-airplay-server/blob/a46cca0a6a1274e9e33c0e750f0f1c1eb1d881ea/LICENSE).
This build is for private device testing. Review licensing and corresponding
source requirements before redistributing an APK.

## Build and test

Bazel supplies the JDK, SDK, NDK, signer and ADB. The first build downloads
the NDK (roughly 800 MB on macOS) to compile the JNI and audio layers.
The bridge links against the packaged protocol and media libraries. Fresh installs use the default
`rules_android` debug signature. If build 0.1 created a local key at
`~/.android/airplaytv-debug.p12`, the deploy command signs a temporary copy
with that key so the TV can update in place. Keep the key on this Mac.
Use this package only for development.

```sh
bazel build //projects/airplaytv/fireos:receiver
bazel run //projects/airplaytv/deploy -- --check
bazel test //projects/airplaytv/...
```

Linux ARM64 CI runs the portable Go, JVM and C++ tests. Google's Linux
packaging tools require x86-64, so Bazel skips the APK and its deploy binary
on that host. The JVM tests cover receiver identity, port fallback, picture
fitting and AVC startup. A physical device is still needed to verify Android
lifecycle, decoder output, remote control input and audible sync.

## Package layout

- `core/audio` contains C++17 recovery code for 44.1 kHz stereo PCM. It
  accepts a sample queue and a clock. A future Vega adapter could reuse it
  if the platform exposes PCM and presentation timestamps.
- `fireos/native/timeline` connects that logic to the pinned receiver queue.
  Its integration test exercises the real patched upstream buffer.
- `fireos/java/app` contains the activity, session, JNI entry points and Android
  adapters for service discovery, MediaCodec and the TV controls.
  The sibling `receiver`, `video` and `ui` packages contain pure Java logic for
  endpoint selection, AVC startup and picture sizing.
- Tests live beside their implementation. Gazelle generates C++ libraries and
  tests via `gazelle_cc`. The upstream JVM extension generates a library and
  JUnit targets in each tested Java package. Only the libraries go into
  the APK.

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
