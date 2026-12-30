package com.ayush0624.airplaytv.video;

/** AVC startup and output polling policy for the Fire TV decoder. */
public final class VideoFrames {
    private VideoFrames() {}

    // Check more often in the first half of a 60 Hz interval, then back off
    // while the sender is idle.
    public static int pollDelay(long ageMs) {
        if (ageMs >= 16) return 4;
        return ageMs < 8 ? 1 : 2;
    }

    // Accept a sequence parameter set (SPS) or IDR slice anywhere in the
    // Annex B access unit so the decoder can start with its reference data.
    public static boolean hasKeyframe(byte[] data) {
        for (int i = 2; i + 1 < data.length; i++) {
            if (data[i] == 1 && data[i - 1] == 0 && data[i - 2] == 0) {
                int type = data[i + 1] & 31;
                if (type == 7 || type == 5) return true;
            }
        }
        return false;
    }
}
