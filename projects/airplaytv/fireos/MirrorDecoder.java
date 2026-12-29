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
    private int generation;
    private long started, received, decoded, presented, lastInput;
    private boolean fastPolling;
    private final long[] inputPts = new long[64];
    private final long[] inputTimes = new long[64];
    private long samples, totalNs, maxNs;

    synchronized void setFastPolling(boolean enabled) {
        if (fastPolling == enabled) return;
        if (samples > 0) logStats();
        fastPolling = enabled;
    }

    // Check more often in the first half of a 60 Hz interval, then back off
    // while the sender is idle. Standard keeps the original 4 ms schedule.
    static int pollDelay(boolean fast, long ageMs) {
        if (!fast || ageMs >= 16) return 4;
        return ageMs < 8 ? 1 : 2;
    }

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

    // Overlap codec initialization with stream setup. Never hold the native
    // connection thread waiting for hardware, or feed inter frames before SPS.
    synchronized void prepare() {
        int session = generation;
        output.post(() -> {
            synchronized (this) {
                if (session != generation || closed || codec != null || !surface.isValid()) return;
                try {
                    start();
                } catch (IOException | RuntimeException error) {
                    Log.w(TAG, "AVC warmup failed, retrying on first frame", error);
                    reset();
                }
            }
        });
    }

    synchronized void feed(byte[] data, long ntpTimeNs) {
        if (closed || !surface.isValid()) return;
        try {
            if (received == 0 && !hasKeyframe(data)) return;
            if (codec == null) {
                start();
            }
            received++;
            int slot = (int) (received % inputPts.length);
            inputPts[slot] = ntpTimeNs / 1000L;
            inputTimes[slot] = System.nanoTime();
            // Drain even when the decoder is full. Waiting only for an input
            // callback can leave all buffers held by the output side on Fire OS 6.
            long deadline = SystemClock.uptimeMillis() + (decoded == 0 ? 1000 : 500);
            int index;
            do {
                drain();
                index = codec.dequeueInputBuffer(2000);
            } while (index < 0 && SystemClock.uptimeMillis() < deadline);
            if (index < 0) {
                throw new IllegalStateException("AVC decoder stopped accepting frames");
            }
            ByteBuffer input = codec.getInputBuffer(index);
            if (input == null || data.length > input.capacity()) {
                throw new IllegalStateException("Invalid AVC input buffer for " + data.length + " bytes");
            }
            // Keep the in-band SPS, PPS and picture together as supplied by UxPlay.
            input.clear();
            input.put(data);
            codec.queueInputBuffer(index, 0, data.length, inputPts[slot], 0);
            if (received == 1) Log.i(TAG, "Queued initial AVC packet, bytes=" + data.length);
            drain();
            // A static desktop can stop sending before the final output is ready.
            lastInput = SystemClock.uptimeMillis();
            output.removeCallbacks(drainTail);
            if (decoded < received) output.postDelayed(drainTail, pollDelay(fastPolling, 0));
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
        codec.start();
        started = SystemClock.elapsedRealtime();
        Log.i(TAG, codec.getName() + " decoding " + width + "x" + height);
    }

    private final Runnable drainTail = this::finishPending;

    private synchronized void finishPending() {
        if (codec == null) return;
        try {
            drain();
            // Bound polling after the sender goes idle. No callbacks into this
            // monitor from MediaCodec, which holds a listener lock on Android 7.
            long age = SystemClock.uptimeMillis() - lastInput;
            if (decoded < received && age < 150) {
                output.postDelayed(drainTail, pollDelay(fastPolling, age));
            }
        } catch (RuntimeException error) {
            fail(error);
        }
    }

    private void drain() {
        int newest = -1;
        long pts = 0;
        while (true) {
            int index = codec.dequeueOutputBuffer(info, 0);
            if (index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                Log.i(TAG, "Output " + codec.getOutputFormat());
            } else if (index < 0) {
                break;
            } else {
                // Keep every compressed reference picture. Only skip display of
                // stale pictures when a newer decoded one is already available.
                if (newest >= 0) codec.releaseOutputBuffer(newest, false);
                newest = index;
                pts = info.presentationTimeUs;
                decoded++;
            }
        }
        if (newest < 0) return;
        codec.releaseOutputBuffer(newest, System.nanoTime());
        recordDelay(pts);
        if (++presented == 1) {
            Log.i(TAG, "First decoded frame sent to surface");
            listener.firstFrame();
        }
        if (presented == 60 || presented % 300 == 0) logStats();
    }

    // Use the sender timestamp only as a correlation ID. Measure both ends
    // on the TV clock to avoid including any sender clock offset.
    private void recordDelay(long pts) {
        for (long i = received; i > 0 && i > received - inputPts.length; i--) {
            int slot = (int) (i % inputPts.length);
            if (inputPts[slot] != pts) continue;
            long ns = System.nanoTime() - inputTimes[slot];
            totalNs += ns;
            maxNs = Math.max(maxNs, ns);
            samples++;
            return;
        }
    }

    private void logStats() {
        long elapsed = SystemClock.elapsedRealtime() - started;
        Log.i(TAG, "elapsedMs=" + elapsed + " received=" + received + " decoded=" + decoded
                + " sentToSurface=" + presented + " skipped=" + (decoded - presented)
                + " fast=" + fastPolling + " samples=" + samples
                + " meanUs=" + totalNs / Math.max(1, samples) / 1000 + " maxUs=" + maxNs / 1000);
        samples = totalNs = maxNs = 0;
    }

    private void fail(Exception error) {
        Log.e(TAG, "AVC decoder failed", error);
        reset();
        listener.failed("Video decoder failed.");
    }

    synchronized void reset() {
        generation++;
        if (codec == null) return;
        logStats();
        output.removeCallbacks(drainTail);
        MediaCodec previous = codec;
        codec = null;
        received = decoded = presented = 0;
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
