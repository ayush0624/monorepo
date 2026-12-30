package com.ayush0624.airplaytv.ui;

/** Aspect-preserving picture preview, with a TV-local overscan adjustment. */
final class PictureSize {
    static final int FULL = 100;
    private static final int MIN = 80;

    static final class Bounds {
        final int width;
        final int height;

        Bounds(int width, int height) {
            this.width = width;
            this.height = height;
        }
    }

    private int percent;

    PictureSize(int savedPercent) {
        percent = clamp(savedPercent);
    }

    private static int clamp(long value) {
        return (int) Math.max(MIN, Math.min(FULL, value));
    }

    int percent() {
        return percent;
    }

    void adjust(int delta) {
        percent = clamp((long) percent + delta);
    }

    /** No bounds are available until both the display and stream have dimensions. */
    Bounds fit(int screenWidth, int screenHeight, int width, int height) {
        if (screenWidth <= 0 || screenHeight <= 0 || width <= 0 || height <= 0) return null;
        float scale = Math.min(screenWidth / (float) width, screenHeight / (float) height)
                * (percent / 100f);
        return new Bounds(Math.round(width * scale), Math.round(height * scale));
    }
}
