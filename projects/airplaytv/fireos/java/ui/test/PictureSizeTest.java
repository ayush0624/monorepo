package com.ayush0624.airplaytv.ui;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;

import org.junit.Test;

public final class PictureSizeTest {
    private static void assertBounds(PictureSize.Bounds bounds, int width, int height) {
        assertNotNull(bounds);
        assertEquals("width", width, bounds.width);
        assertEquals("height", height, bounds.height);
    }

    @Test
    public void adjustsOverscanOnePercentAtATime() {
        PictureSize preview = new PictureSize(95);
        assertBounds(preview.fit(1920, 1080, 3840, 2160), 1824, 1026);
        preview.adjust(-1);
        assertBounds(preview.fit(1920, 1080, 3840, 2160), 1805, 1015);
        preview.adjust(1);
        assertEquals(95, preview.percent());
    }

    @Test
    public void fitsDesktopWithoutCroppingOrStretching() {
        PictureSize preview = new PictureSize(100);
        assertBounds(preview.fit(1920, 1080, 1440, 900), 1728, 1080);
        assertBounds(preview.fit(1280, 720, 1920, 1080), 1280, 720);
    }

    @Test
    public void refitsPhoneAfterRotation() {
        PictureSize preview = new PictureSize(100);
        assertBounds(preview.fit(1920, 1080, 498, 1080), 498, 1080);
        assertBounds(preview.fit(1920, 1080, 1080, 498), 1920, 885);
    }

    @Test
    public void waitsForDisplayAndStreamDimensions() {
        PictureSize preview = new PictureSize(100);
        assertNull(preview.fit(0, 1080, 1920, 1080));
        assertNull(preview.fit(1920, 1080, 1920, 0));
    }

    @Test
    public void limitsAdjustmentAtMinimum() {
        PictureSize preview = new PictureSize(80);
        assertEquals(80, preview.percent());
        preview.adjust(-1);
        assertEquals(80, preview.percent());
        assertBounds(preview.fit(1920, 1080, 1920, 1080), 1536, 864);
    }

    @Test
    public void limitsAdjustmentAtMaximum() {
        PictureSize preview = new PictureSize(100);
        assertEquals(100, preview.percent());
        preview.adjust(1);
        assertEquals(100, preview.percent());
    }
}
