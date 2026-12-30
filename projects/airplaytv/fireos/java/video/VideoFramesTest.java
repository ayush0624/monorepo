package com.ayush0624.airplaytv.video;

public final class VideoFramesTest {
    public static void main(String[] args) {
        acceptsDecoderStartupData();
        rejectsIncompleteOrDependentFrames();
        backsOffAsTheSenderGoesIdle();
    }

    private static void acceptsDecoderStartupData() {
        check(VideoFrames.hasKeyframe(new byte[]{0, 0, 0, 1, 0x67, 0x64, 0, 0x28}),
                "Four-byte start code with SPS");
        check(VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x65}),
                "Three-byte start code with IDR header at the end of the buffer");
        check(VideoFrames.hasKeyframe(new byte[]{
                0, 0, 0, 1, 0x09, 0x10,  // Access unit delimiter
                0, 0, 1, 0x68, 0x12,     // Picture parameter set
                0, 0, 1, 0x45, 0x22      // IDR slice with different reference priority
        }), "Scan past non-picture headers and mask the reference priority bits");
    }

    private static void rejectsIncompleteOrDependentFrames() {
        check(!VideoFrames.hasKeyframe(new byte[0]), "Empty input");
        check(!VideoFrames.hasKeyframe(new byte[]{0, 0, 0, 1}), "Truncated start code without header");
        check(!VideoFrames.hasKeyframe(new byte[]{0, 1, 0x65}), "Missing leading zero");
        check(!VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x68, 0, 0, 1, 0x41, 0x65}),
                "PPS and dependent slice with an IDR-like payload byte");
        check(!VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x06, 0, 0, 3, 1, 0x67}),
                "Emulation prevention byte protects a start-code-like payload");
    }

    private static void backsOffAsTheSenderGoesIdle() {
        check(VideoFrames.pollDelay(0) == 1, "Poll promptly after input");
        check(VideoFrames.pollDelay(7) == 1, "Fast polling through 7 ms");
        check(VideoFrames.pollDelay(8) == 2, "Back off at 8 ms");
        check(VideoFrames.pollDelay(15) == 2, "Intermediate polling through 15 ms");
        check(VideoFrames.pollDelay(16) == 4, "Back off again at 16 ms");
        check(VideoFrames.pollDelay(149) == 4, "Keep checking for the final desktop frame");
    }

    private static void check(boolean condition, String message) {
        if (!condition) throw new AssertionError(message);
    }
}
