package com.ayush0624.airplaytv.video;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

public final class VideoFramesTest {
    @Test
    public void acceptsFourByteStartCodeWithSequenceParameterSet() {
        assertTrue(VideoFrames.hasKeyframe(new byte[]{0, 0, 0, 1, 0x67, 0x64, 0, 0x28}));
    }

    @Test
    public void acceptsThreeByteStartCodeWithFinalIdrHeader() {
        assertTrue(VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x65}));
    }

    @Test
    public void findsIdrSliceAfterNonPictureHeaders() {
        assertTrue(VideoFrames.hasKeyframe(new byte[]{
                0, 0, 0, 1, 0x09, 0x10,  // Access unit delimiter
                0, 0, 1, 0x68, 0x12,     // Picture parameter set
                0, 0, 1, 0x45, 0x22      // IDR slice with different reference priority
        }));
    }

    @Test
    public void rejectsIncompleteHeaders() {
        assertFalse(VideoFrames.hasKeyframe(new byte[0]));
        assertFalse(VideoFrames.hasKeyframe(new byte[]{0, 0, 0, 1}));
        assertFalse(VideoFrames.hasKeyframe(new byte[]{0, 1, 0x65}));
    }

    @Test
    public void ignoresIdrLikePayloadInDependentSlice() {
        assertFalse(VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x68, 0, 0, 1, 0x41, 0x65}));
    }

    @Test
    public void respectsEmulationPreventionByte() {
        assertFalse(VideoFrames.hasKeyframe(new byte[]{0, 0, 1, 0x06, 0, 0, 3, 1, 0x67}));
    }

    @Test
    public void backsOffAsTheSenderGoesIdle() {
        assertEquals(1, VideoFrames.pollDelay(0));
        assertEquals(1, VideoFrames.pollDelay(7));
        assertEquals(2, VideoFrames.pollDelay(8));
        assertEquals(2, VideoFrames.pollDelay(15));
        assertEquals(4, VideoFrames.pollDelay(16));
        assertEquals(4, VideoFrames.pollDelay(149));
    }
}
