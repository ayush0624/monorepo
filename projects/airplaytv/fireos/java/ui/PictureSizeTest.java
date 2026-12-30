package com.ayush0624.airplaytv.ui;

public final class PictureSizeTest {
    private static void check(boolean condition, String message) {
        if (!condition) throw new AssertionError(message);
    }

    private static void expectBounds(PictureSize.Bounds bounds, int width, int height) {
        check(bounds != null, "expected a fitted picture");
        check(bounds.width == width && bounds.height == height,
                "expected " + width + "x" + height + ", got " + bounds.width + "x" + bounds.height);
    }

    private static void overscan() {
        PictureSize preview = new PictureSize(95);
        expectBounds(preview.fit(1920, 1080, 3840, 2160), 1824, 1026);
        preview.adjust(-1);
        expectBounds(preview.fit(1920, 1080, 3840, 2160), 1805, 1015);
        preview.adjust(1);
        check(preview.percent() == 95, "restore one preview step");
    }

    private static void aspectAndRotation() {
        PictureSize preview = new PictureSize(100);
        expectBounds(preview.fit(1920, 1080, 1440, 900), 1728, 1080);
        expectBounds(preview.fit(1920, 1080, 498, 1080), 498, 1080);
        expectBounds(preview.fit(1920, 1080, 1080, 498), 1920, 885);
        expectBounds(preview.fit(1280, 720, 1920, 1080), 1280, 720);
        check(preview.fit(0, 1080, 1920, 1080) == null, "wait for display layout");
        check(preview.fit(1920, 1080, 1920, 0) == null, "wait for stream dimensions");
    }

    private static void limits() {
        PictureSize preview = new PictureSize(-1);
        check(preview.percent() == 80, "clamp saved size below minimum");
        preview.adjust(-1);
        check(preview.percent() == 80, "stop at minimum");
        expectBounds(preview.fit(1920, 1080, 1920, 1080), 1536, 864);
        preview = new PictureSize(150);
        check(preview.percent() == 100, "clamp saved size above maximum");
        preview.adjust(1);
        check(preview.percent() == 100, "stop at maximum");
    }

    public static void main(String[] args) {
        overscan();
        aspectAndRotation();
        limits();
    }
}
