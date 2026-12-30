package com.ayush0624.airplaytv;

/** Detect stale mirrored audio without interrupting normal jitter or a draining queue. */
final class AudioBacklog {
    static final int SAMPLE_MS = 100;
    private static final int HIGH_MS = 350;
    private static final int CONFIRM_MS = 200;
    private static final int COOLDOWN_MS = 5000;

    private long firstMs = -1;
    private int firstDepth;
    private long nextAllowedMs;

    void clearWindow() {
        firstMs = -1;
    }

    boolean needsFlush(long nowMs, int depthMs) {
        if (depthMs < HIGH_MS || nowMs < nextAllowedMs) {
            clearWindow();
            return false;
        }
        if (firstMs < 0 || nowMs - firstMs > 3 * SAMPLE_MS) {
            firstMs = nowMs;
            firstDepth = depthMs;
            return false;
        }
        long elapsed = nowMs - firstMs;
        if (elapsed < CONFIRM_MS) return false;
        clearWindow();
        // During a pause audio drains by roughly one millisecond per millisecond.
        // Allow for hardware output bursts and leave that drain uninterrupted.
        if (firstDepth - depthMs >= elapsed / 2) return false;
        nextAllowedMs = nowMs + COOLDOWN_MS;
        return true;
    }
}
