package com.ayush0624.airplaytv;

import android.media.MediaCodec;
import android.media.MediaFormat;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.SystemClock;
import android.util.Log;
import android.view.Surface;

import java.io.IOException;
import java.nio.ByteBuffer;

/** Decodes one Annex B access unit per native callback into a caller-owned surface. */
final class MirrorDecoder implements AutoCloseable {
    interface Listener {
        void firstFrame();
        void failed(String reason);
    }

    private static final String TAG = "MirrorDecoder";
    private final Surface surface;
    private final Listener listener;
    private final HandlerThread thread = new HandlerThread("MirrorOutput");
    private final Handler output;
    private final MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
    private MediaCodec codec;
    private int width = 1920;
    private int height = 1080;
    private boolean closed;
    private long started, received, released, rendered, drops;

    MirrorDecoder(Surface surface, Listener listener) {
        this.surface = surface;
        this.listener = listener;
        thread.start();
        output = new Handler(thread.getLooper());
    }

    synchronized void size(int width, int height) {
        if (width <= 0 || height <= 0 || (width == this.width && height == this.height)) return;
        reset();
        this.width = width;
        this.height = height;
    }

    synchronized void feed(byte[] data, long ntpTimeNs) {
        if (closed || !surface.isValid()) return;
        try {
            if (codec == null) {
                if (!hasKeyframe(data)) return;
                start();
            }
            received++;
            // Drain even when the decoder is full. Waiting only for an input
            // callback can leave all buffers held by the output side on Fire OS 6.
            long deadline = SystemClock.uptimeMillis() + (received == 1 ? 500 : 32);
            int index;
            do {
                drain();
                index = codec.dequeueInputBuffer(2000);
            } while (index < 0 && SystemClock.uptimeMillis() < deadline);
            if (index < 0) {
                if (++drops == 1) logStats();
                return;
            }
            ByteBuffer input = codec.getInputBuffer(index);
            if (input == null || data.length > input.capacity()) {
                throw new IllegalStateException("Invalid AVC input buffer for " + data.length + " bytes");
            }
            // Keep the in-band SPS, PPS and picture together as supplied by UxPlay.
            input.clear();
            input.put(data);
            codec.queueInputBuffer(index, 0, data.length, ntpTimeNs / 1000L, 0);
            if (received == 1) Log.i(TAG, "Queued initial AVC packet, bytes=" + data.length);
            drain();
            // A static desktop can stop sending before the final output is ready.
            output.removeCallbacks(drainTail);
            output.postDelayed(drainTail, 20);
        } catch (IOException | RuntimeException error) {
            fail(error);
        }
    }

    static boolean hasKeyframe(byte[] data) {
        for (int i = 2; i + 1 < data.length; i++) {
            if (data[i] == 1 && data[i - 1] == 0 && data[i - 2] == 0) {
                int type = data[i + 1] & 31;
                if (type == 7 || type == 5) return true;
            }
        }
        return false;
    }

    private void start() throws IOException {
        MediaFormat format = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, width, height);
        format.setInteger(MediaFormat.KEY_FRAME_RATE, 60);
        format.setInteger(MediaFormat.KEY_MAX_INPUT_SIZE, 2 * 1024 * 1024);
        codec = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_VIDEO_AVC);
        codec.configure(format, surface, null, 0);
        codec.setOnFrameRenderedListener(this::frameRendered, output);
        codec.start();
        started = SystemClock.elapsedRealtime();
        Log.i(TAG, codec.getName() + " decoding " + width + "x" + height);
    }

    private final Runnable drainTail = this::finishPending;

    private synchronized void finishPending() {
        if (codec == null) return;
        try {
            drain();
        } catch (RuntimeException error) {
            fail(error);
        }
    }

    private void drain() {
        while (true) {
            int index = codec.dequeueOutputBuffer(info, 0);
            if (index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                Log.i(TAG, "Output " + codec.getOutputFormat());
            } else if (index < 0) {
                return;
            } else {
                // The sender's NTP timestamp is not the TV's monotonic display clock.
                codec.releaseOutputBuffer(index, System.nanoTime());
                if (++released == 1) {
                    Log.i(TAG, "First decoded frame sent to surface");
                    listener.firstFrame();
                }
                if (released % 300 == 0) logStats();
            }
        }
    }

    // Older Android releases can omit render notifications. Use them only for telemetry.
    private synchronized void frameRendered(MediaCodec source, long ptsUs, long nanoTime) {
        if (source == codec && ++rendered == 1) Log.i(TAG, "First frame rendered");
    }

    private void logStats() {
        long elapsed = SystemClock.elapsedRealtime() - started;
        Log.i(TAG, "elapsedMs=" + elapsed + " received=" + received + " released=" + released
                + " rendered=" + rendered + " inputTimeouts=" + drops);
    }

    private void fail(Exception error) {
        Log.e(TAG, "AVC decoder failed", error);
        reset();
        listener.failed("Video decoder failed.");
    }

    synchronized void reset() {
        if (codec == null) return;
        logStats();
        output.removeCallbacks(drainTail);
        MediaCodec previous = codec;
        codec = null;
        received = released = rendered = drops = 0;
        try {
            previous.release();
        } catch (RuntimeException error) {
            Log.w(TAG, "Releasing decoder", error);
        }
    }

    @Override public synchronized void close() {
        closed = true;
        reset();
        thread.quitSafely();
    }
}
