# Vega OS receiver feasibility

Vega support is unverified. The Fire OS APK runs on Android. A Vega receiver
needs a separate `.vpkg`, platform APIs and deployment target. Keep Android
classes and ADB out of shared session and timing code.

## Establish a baseline on a retail Stick

Record the model, OS and SDK versions. Install the Vega 2.0 SDK and follow
[Developer Mode setup](https://developer.amazon.com/docs/vega/2.0/developer-mode)
with an Amazon Developer account. Expect a reboot. The [virtual device](https://developer.amazon.com/docs/vega/2.0/vvd-limitations)
doesn't enforce every retail permission.

Use [Amazon's CLI](https://developer.amazon.com/docs/vega/2.0/cli-tools) in a
scratch directory outside the checkout to isolate deployment from the receiver.

```sh
vega device list
vega project generate --template helloWorld --name ReceiverProbe \
  --packageId com.example.receiverprobe --outputDir ReceiverProbe
cd ReceiverProbe
npm install
npx react-native build-vega
```

Set `VPKG` to the generated device package path, `COMPONENT` to the interactive
component ID in `manifest.toml` and `DEVICE` to the physical device serial from
the list. Confirm the sample opens on the TV.

```sh
vega run-app "${VPKG:?}" "${COMPONENT:?}" -d "${DEVICE:?}"
```

## Check receiver capabilities

The sample only checks installation. Extend the probe one step at a time.
[Amazon's porting guide](https://developer.amazon.com/docs/vega-api/2.0/porting-libraries)
directs developers who need native API access to request it through the Vega
Developer Forum. Record missing APIs or denied permissions before investing
in a native port.

1. **Local network.** Advertise a test TCP listener over multicast DNS on
   the Stick. From a Mac on the same LAN, run
   `dns-sd -B _receiverprobe._tcp local.` and resolve the instance with
   `dns-sd -L ReceiverProbe _receiverprobe._tcp local.`. Verify an inbound
   connection, UDP delivery and rediscovery after a Wi-Fi reconnect.
2. **Playback.** Feed a known 1080p60 H.264 stream with synchronized audio
   to the device decoder. Log input, presented and dropped frames, frame
   intervals and audio drift for 30 minutes. Repeat with a real Mac and
   iPhone once mirroring works. Record the frame rate each sender supplies.
3. **[Lifecycle](https://developer.amazon.com/docs/vega/2.0/foreground-background).**
   Repeat discovery and connection after Home, another app, sleep and reboot.
   Check whether the receiver can return to the foreground on a connection.
   If only foreground sessions work, document the need to open the app first.

Only claim support for combinations demonstrated on hardware. Keep Vega
packaging and installation separate from the Fire OS Bazel targets.
