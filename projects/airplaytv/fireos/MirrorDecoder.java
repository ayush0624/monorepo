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
import java.util.ArrayDeque;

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
    private final ArrayDeque<Integer> slots = new ArrayDeque<>();
    private MediaCodec codec;
    private int width = 1920;
    private int height = 1080;
    private boolean closed;
    private long started, received, rendered, drops;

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
            int offset = 0;
            if (codec == null) {
                // UxPlay prepends SPS and PPS to the first picture, sometimes followed by SEI.
                if (!isNal(data, 0, 7)) return;
                int pps = nextNal(data, 4);
                if (!isNal(data, pps, 8)) return;
                offset = nextNal(data, pps + 4);
                start(data, pps, offset);
            }
            if (offset == data.length) return;
            received++;
            // Never accumulate an unbounded queue of stale video. Allow extra startup time.
            MediaCodec current = codec;
            long deadline = SystemClock.uptimeMillis() + (received == 1 ? 500 : 32);
            while (slots.isEmpty()) {
                long remaining = deadline - SystemClock.uptimeMillis();
                if (remaining <= 0) {
                    drops++;
                    return;
                }
                wait(remaining);
                if (current != codec) return;
            }
            int index = slots.removeFirst();
            ByteBuffer input = current.getInputBuffer(index);
            int length = data.length - offset;
            if (input == null || length > input.capacity()) {
                throw new IllegalStateException("Invalid AVC input buffer for " + length + " bytes");
            }
            input.clear();
            input.put(data, offset, length);
            current.queueInputBuffer(index, 0, length, ntpTimeNs / 1000L, 0);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
        } catch (IOException | RuntimeException error) {
            fail(error);
        }
    }

    private static boolean isNal(byte[] data, int index, int type) {
        return index <= data.length - 5 && data[index] == 0 && data[index + 1] == 0
                && data[index + 2] == 0 && data[index + 3] == 1 && (data[index + 4] & 31) == type;
    }

    private static int nextNal(byte[] data, int from) {
        for (int i = from; i <= data.length - 5; i++) {
            if (data[i] == 0 && data[i + 1] == 0 && data[i + 2] == 0 && data[i + 3] == 1) return i;
        }
        return data.length;
    }

    private void start(byte[] data, int pps, int picture) throws IOException {
        MediaFormat format = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, width, height);
        format.setByteBuffer("csd-0", ByteBuffer.wrap(data, 0, pps).slice());
        format.setByteBuffer("csd-1", ByteBuffer.wrap(data, pps, picture - pps).slice());
        format.setInteger(MediaFormat.KEY_FRAME_RATE, 60);
        format.setInteger(MediaFormat.KEY_MAX_INPUT_SIZE, 2 * 1024 * 1024);
        codec = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_VIDEO_AVC);
        codec.setCallback(new Callbacks(), output);
        codec.configure(format, surface, null, 0);
        codec.setOnFrameRenderedListener(this::frameRendered, output);
        codec.start();
        started = SystemClock.elapsedRealtime();
        Log.i(TAG, codec.getName() + " decoding " + width + "x" + height);
    }

    private final class Callbacks extends MediaCodec.Callback {
        @Override public void onInputBufferAvailable(MediaCodec source, int index) {
            synchronized (MirrorDecoder.this) {
                if (source != codec) return;
                slots.addLast(index);
                MirrorDecoder.this.notifyAll();
            }
        }

        @Override public void onOutputBufferAvailable(MediaCodec source, int index, MediaCodec.BufferInfo info) {
            synchronized (MirrorDecoder.this) {
                if (source != codec) return;
                try {
                    source.releaseOutputBuffer(index, true);
                } catch (RuntimeException error) {
                    fail(error);
                }
            }
        }

        @Override public void onError(MediaCodec source, MediaCodec.CodecException error) {
            synchronized (MirrorDecoder.this) {
                if (source == codec) fail(error);
            }
        }

        @Override public void onOutputFormatChanged(MediaCodec source, MediaFormat format) {
            Log.i(TAG, "Output " + format);
        }
    }

    private void frameRendered(MediaCodec source, long ptsUs, long nanoTime) {
        boolean first;
        synchronized (this) {
            if (source != codec) return;
            first = ++rendered == 1;
            if (rendered % 300 == 0) logStats();
        }
        if (first) listener.firstFrame();
    }

    private void logStats() {
        long elapsed = SystemClock.elapsedRealtime() - started;
        Log.i(TAG, "elapsedMs=" + elapsed + " received=" + received
                + " rendered=" + rendered + " inputTimeouts=" + drops);
    }

    private void fail(Exception error) {
        Log.e(TAG, "AVC decoder failed", error);
        reset();
        output.post(() -> listener.failed("Video decoder failed."));
    }

    synchronized void reset() {
        if (codec == null) return;
        logStats();
        MediaCodec previous = codec;
        codec = null;
        slots.clear();
        notifyAll();
        received = rendered = drops = 0;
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
