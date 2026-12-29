package io.github.jqssun.airplay.bridge;

import java.util.Map;

/**
 * JNI ABI exported by jqssun/android-airplay-server v0.0.36.
 * Preserve the binary class name, method names and callbacks when shrinking.
 */
public final class NativeBridge {
    public NativeBridge() {
        System.loadLibrary("airplay_native");
    }

    public interface Callbacks {
        void onLog(String message);
        void onDisplayPin(String pin);
        void onConnectionInit();
        void onConnectionDestroy();
        void onConnectionReset(int reason);
        void onMirrorRunning(boolean running);
        void onVideoSize(float sourceWidth, float sourceHeight, float width, float height);
        void onVideoData(byte[] data, long ntpTimeNs, boolean hevc);
        void onAudioFormat(int codec, int framesPerPacket, boolean usingScreen);
        void onAudioTeardown();
        void onClientVolume(float db);
        float onClientVolumeQuery();

        // The bridge looks up these methods even when HLS and metadata are unused.
        void onMetadata(byte[] data);
        void onCoverArt(byte[] data);
        void onProgress(long start, long current, long end);
        void onDacpId(String id, String remote);
        void onVideoPlay(String url, float seconds);
        void onVideoScrub(float seconds);
        void onVideoRate(float rate);
        void onVideoStop();
        void onVideoSessionPoll();
    }

    public native long nativeInit(Callbacks callbacks, byte[] address, String name,
            String keyPath, boolean noHold, boolean requirePin);
    public native int nativeStart(long handle, int port);
    public native void nativeStop(long handle);
    public native void nativeDestroy(long handle);

    public native void nativeSetDisplaySize(long handle, int width, int height, int fps);
    public native void nativeSetPlist(long handle, String key, int value);
    public native void nativeSetH265Enabled(long handle, boolean enabled);
    public native void nativeSetHlsEnabled(long handle, boolean enabled);
    public native void nativeSetCodecs(long handle, boolean alac, boolean aac);
    public native void nativeSetFeature(long handle, int bit, boolean enabled);
    public native String nativeGetServerName(long handle);
    public native String nativeGetRaopServiceName(long handle);
    public native Map<String, String> nativeGetAirplayTxtRecords(long handle);
    public native Map<String, String> nativeGetRaopTxtRecords(long handle);

    public native void nativeSetDefaultStreamValues(int sampleRate, int framesPerBurst);
    public native boolean nativeServerAudioConfigure(long handle, int cushionMs, int percentile,
            int bufferFrames, boolean softwareAlac, boolean softwareAac, boolean realtime,
            boolean lowLatency, boolean benchmark);
    public native boolean nativeServerAudioDebug(long handle, java.nio.ByteBuffer buffer);
    public native boolean nativeServerAudioStart(long handle);
    public native void nativeServerAudioStop(long handle);
    public native void nativeServerAudioSetClientGain(long handle, float gain);
    public native void nativeServerAudioFormat(long handle, int codec, int framesPerPacket);
}
