package com.ayush0624.airplaytv;

import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;
import android.media.AudioManager;
import android.net.nsd.NsdManager;
import android.net.wifi.WifiManager;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.util.Log;
import android.view.Surface;

import io.github.jqssun.airplay.bridge.NativeBridge;

import java.io.File;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.security.SecureRandom;
import java.util.function.IntUnaryOperator;

/** Owns one foreground receiver session, bound to the lifetime of its surface. */
final class Receiver implements AutoCloseable, NativeBridge.Callbacks {
    interface Listener {
        void ready(String name);
        void pin(String code);
        void connecting();
        void playing();
        void size(int width, int height);
        void failed(String reason);
    }

    private static final String TAG = "AirPlayTV";
    private static final int MIRROR_FEATURE = 7;
    private static final int AUDIO_FEATURE = 9;
    private static final int FPS = 60;
    // Near the healthy startup queue. The adaptive tuner reached 1000 ms
    // across pauses and retained that target when playback resumed.
    private static final int AUDIO_CUSHION_MS = 90;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final Context context;
    private final Listener listener;
    private final Discovery discovery;
    private final MirrorDecoder decoder;
    private NativeBridge bridge;
    private long handle;
    private boolean started;
    private boolean audioStarted;
    private boolean mirroring;
    private final ByteBuffer audioStats = ByteBuffer.allocateDirect(64).order(ByteOrder.LITTLE_ENDIAN);
    private final Runnable checkAudio = this::sampleAudio;
    private final Runnable retryAudio = this::reopenAudio;
    private final AudioBacklog backlog = new AudioBacklog();
    private long nextAudioLog;
    private boolean closed;
    private String name = "AirPlayTV";
    private int connections;
    private volatile float volumeDb;

    Receiver(Activity activity, Surface surface, Listener listener) {
        context = activity.getApplicationContext();
        this.listener = listener;
        discovery = new Discovery(context.getSystemService(NsdManager.class),
                context.getSystemService(WifiManager.class), new Discovery.Listener() {
            @Override public void ready(String registeredName) {
                name = registeredName;
                Log.i(TAG, "Discovery ready");
                if (connections == 0) listener.ready(name);
            }

            @Override public void failed(String reason) {
                fail(reason);
            }
        });
        decoder = new MirrorDecoder(surface, new MirrorDecoder.Listener() {
            @Override public void firstFrame() {
                post(listener::playing);
            }

            @Override public void failed(String reason) {
                post(() -> listener.failed(reason));
            }
        });
    }

    // Generate a stable locally administered unicast ID without reading hardware addresses.
    private byte[] address() {
        SharedPreferences preferences = context.getSharedPreferences("receiver", Context.MODE_PRIVATE);
        long id = preferences.getLong("address", 0);
        if (id == 0) {
            id = new SecureRandom().nextLong();
            preferences.edit().putLong("address", id).apply();
        }
        byte[] bytes = new byte[6];
        for (int i = 0; i < bytes.length; i++) bytes[i] = (byte) (id >>> (8 * i));
        bytes[0] = (byte) ((bytes[0] & 0xfc) | 2);
        return bytes;
    }

    private static int audioProperty(AudioManager manager, String property) {
        try {
            return Integer.parseInt(manager.getProperty(property));
        } catch (NumberFormatException missing) {
            return 0;
        }
    }

    // Other Fire TV services can own 7000. Bind directly to avoid a race between
    // probing and starting. A zero request would just select 7000 again in JNI.
    static int listen(IntUnaryOperator bind) {
        for (int port = 7000; port <= 7009; port++) {
            int bound = bind.applyAsInt(port);
            if (bound > 0) return bound;
        }
        return -1;
    }

    void start() {
        if (closed || started) return;
        try {
            bridge = new NativeBridge();
            AudioManager audio = context.getSystemService(AudioManager.class);
            bridge.nativeSetDefaultStreamValues(
                    audioProperty(audio, AudioManager.PROPERTY_OUTPUT_SAMPLE_RATE),
                    audioProperty(audio, AudioManager.PROPERTY_OUTPUT_FRAMES_PER_BUFFER));
            File key = new File(context.getFilesDir(), "airplay.pem");
            handle = bridge.nativeInit(this, address(), name, key.getAbsolutePath(), false, true);
            if (handle == 0) {
                fail("Could not initialize the receiver.");
                return;
            }
            if (!bridge.nativeServerAudioConfigure(handle, AUDIO_CUSHION_MS, 95, 0,
                    false, false, true, true, false)) {
                Log.w(TAG, "Could not configure native audio");
            }
            bridge.nativeServerAudioSetClientGain(handle, 1f);
            bridge.nativeSetCodecs(handle, true, true);
            bridge.nativeSetH265Enabled(handle, false);
            bridge.nativeSetHlsEnabled(handle, false);
            bridge.nativeSetFeature(handle, MIRROR_FEATURE, true);
            bridge.nativeSetFeature(handle, AUDIO_FEATURE, true);
            bridge.nativeSetPlist(handle, "maxFPS", FPS);
            bridge.nativeSetDisplaySize(handle, 1920, 1080, FPS);
            int port = listen(candidate -> bridge.nativeStart(handle, candidate));
            if (port <= 0) {
                fail("Could not listen on ports 7000–7009.");
                return;
            }
            started = true;
            Log.i(TAG, "Advertising AirPlay on TCP port " + port);
            discovery.start(bridge.nativeGetServerName(handle), bridge.nativeGetRaopServiceName(handle),
                    port, bridge.nativeGetAirplayTxtRecords(handle), bridge.nativeGetRaopTxtRecords(handle));
        } catch (LinkageError | RuntimeException error) {
            Log.e(TAG, "Receiver startup failed", error);
            fail("Could not start AirPlayTV on this device.");
        }
    }

    private void fail(String reason) {
        close();
        listener.failed(reason);
    }

    // Serialize handle access and UI changes with close(). Native workers never wait for main.
    private void post(Runnable action) {
        main.post(() -> {
            if (!closed) action.run();
        });
    }

    @Override public void close() {
        if (closed) return;
        closed = true;
        cancelAudioChecks();
        discovery.close();
        decoder.close();
        if (started) bridge.nativeStop(handle);
        if (handle != 0) bridge.nativeDestroy(handle);
        handle = 0;
    }

    @Override public void onDisplayPin(String pin) {
        long requested = SystemClock.elapsedRealtime();
        post(() -> {
            listener.pin(pin);
            Log.i(TAG, "PIN UI updated, dispatchMs=" + (SystemClock.elapsedRealtime() - requested));
        });
    }

    @Override public void onConnectionInit() {
        Log.i(TAG, "Connection opened");
        post(() -> connections++);
    }

    @Override public void onConnectionDestroy() {
        post(() -> {
            if (connections > 0) connections--;
            if (connections == 0) {
                mirroring = false;
                stopAudio();
                decoder.reset();
                listener.ready(name);
            }
        });
    }

    @Override public void onConnectionReset(int reason) {
        Log.i(TAG, "Receiver connection reset, reason " + reason);
        onMirrorRunning(false);
    }

    @Override public void onMirrorRunning(boolean running) {
        if (running) {
            post(() -> {
                mirroring = true;
                listener.connecting();
            });
            decoder.prepare();
        } else {
            decoder.reset();
            post(() -> {
                mirroring = false;
                stopAudio();
                listener.ready(name);
            });
        }
    }

    @Override public void onVideoSize(float sourceWidth, float sourceHeight, float width, float height) {
        if (width <= 0 || height <= 0) return;
        Log.i(TAG, "Source " + sourceWidth + "x" + sourceHeight + " stream " + width + "x" + height);
        decoder.size((int) width, (int) height);
        post(() -> listener.size((int) width, (int) height));
    }

    @Override public void onVideoData(byte[] data, long ntpTimeNs, boolean hevc) {
        if (!hevc) decoder.feed(data, ntpTimeNs);
    }

    @Override public void onAudioFormat(int codec, int framesPerPacket, boolean usingScreen) {
        post(() -> {
            boolean reused = audioStarted;
            if (!bridge.nativeServerAudioStart(handle)) {
                Log.w(TAG, "Could not open audio output");
                return;
            }
            audioStarted = true;
            bridge.nativeServerAudioFormat(handle, codec, framesPerPacket);
            logAudio(reused ? "resume" : "start");
            cancelAudioChecks();
            nextAudioLog = SystemClock.elapsedRealtime() + 1500;
            main.postDelayed(checkAudio, AudioBacklog.SAMPLE_MS);
        });
    }

    private void sampleAudio() {
        if (closed || !audioStarted) return;
        long now = SystemClock.elapsedRealtime();
        if (bridge.nativeServerAudioDebug(handle, audioStats)) {
            int depth = audioStats.getShort(0) & 0xffff;
            if (mirroring && backlog.needsFlush(now, depth)) {
                reportAudio("recover");
                // Stop/start flushes queued PCM without destroying the AAC decoder
                // or changing the video clock. No restart on an ordinary pause.
                bridge.nativeServerAudioStop(handle);
                audioStarted = bridge.nativeServerAudioStart(handle);
                if (!audioStarted) {
                    Log.w(TAG, "Retrying audio output after recovery");
                    main.postDelayed(retryAudio, 250);
                    return;
                }
                nextAudioLog = now + 500;
            } else if (now >= nextAudioLog) {
                reportAudio("playing");
                nextAudioLog = now + 5000;
            }
        } else {
            backlog.clearWindow();
        }
        main.postDelayed(checkAudio, AudioBacklog.SAMPLE_MS);
    }


    private void reopenAudio() {
        if (closed || audioStarted || !mirroring) return;
        audioStarted = bridge.nativeServerAudioStart(handle);
        if (audioStarted) main.postDelayed(checkAudio, AudioBacklog.SAMPLE_MS);
        else Log.e(TAG, "Could not reopen audio output");
    }

    private void logAudio(String phase) {
        if (audioStarted && bridge.nativeServerAudioDebug(handle, audioStats)) reportAudio(phase);
    }

    // First fields of the pinned engine's packed AudioDebugData. No audio samples.
    private void reportAudio(String phase) {
        Log.i(TAG, "Audio " + phase + " backlogMs=" + (audioStats.getShort(0) & 0xffff)
                + " cushionMs=" + (audioStats.getShort(2) & 0xffff)
                + " trims=" + audioStats.getInt(4) + " drops=" + audioStats.getInt(8)
                + " silenceGaps=" + audioStats.getInt(12) + " underruns=" + audioStats.getInt(16));
    }

    private void cancelAudioChecks() {
        main.removeCallbacks(checkAudio);
        main.removeCallbacks(retryAudio);
        backlog.clearWindow();
    }

    private void stopAudio() {
        cancelAudioChecks();
        if (audioStarted) bridge.nativeServerAudioStop(handle);
        audioStarted = false;
    }

    @Override public void onAudioTeardown() {
        post(() -> {
            if (mirroring) {
                cancelAudioChecks();
                logAudio("pause");
            } else {
                stopAudio();
            }
        });
    }

    @Override public float onClientVolumeQuery() {
        return volumeDb;
    }

    @Override public void onClientVolume(float db) {
        volumeDb = Math.min(0, db);
        float gain = db < -30 ? 0 : (float) Math.pow(10, volumeDb / 20);
        post(() -> bridge.nativeServerAudioSetClientGain(handle, gain));
    }

    // Discard native logs and metadata so private sender information never reaches Logcat.
    @Override public void onLog(String message) {}
    @Override public void onMetadata(byte[] data) {}
    @Override public void onCoverArt(byte[] data) {}
    @Override public void onProgress(long start, long current, long end) {}
    @Override public void onDacpId(String id, String remote) {}
    @Override public void onVideoPlay(String url, float seconds) {}
    @Override public void onVideoScrub(float seconds) {}
    @Override public void onVideoRate(float rate) {}
    @Override public void onVideoStop() {}
    @Override public void onVideoSessionPoll() {}
}
