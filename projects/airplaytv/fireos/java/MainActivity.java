package com.ayush0624.airplaytv;

import android.app.Activity;
import android.graphics.Typeface;
import android.os.Bundle;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.SurfaceHolder;
import android.view.SurfaceView;
import android.view.View;
import android.view.WindowManager;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;

import com.ayush0624.airplaytv.receiver.Receiver;
import com.ayush0624.airplaytv.ui.Backdrop;
import com.ayush0624.airplaytv.ui.PictureControls;

/** A foreground receiver. Back or Home ends the network session. */
public final class MainActivity extends Activity implements SurfaceHolder.Callback, Receiver.Listener {
    private FrameLayout root, overlay;
    private SurfaceView video;
    private PictureControls picture;
    private TextView heading, detail;
    private Receiver receiver;
    private boolean visible, retry, pairing;
    private String name = "AirPlayTV";
    private boolean waitingForVideo;
    private final Runnable progress = () -> show(name, "Connecting…");
    private final Runnable videoTimeout = () -> failed("No video received from the decoder.");
    private final Runnable expirePin = () -> {
        pairing = false;
        ready(name);
    };

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        root = new FrameLayout(this);
        root.setBackgroundColor(0xff000000);
        video = new SurfaceView(this);
        video.getHolder().addCallback(this);
        root.addView(video);
        picture = new PictureControls(root, video, getPreferences(MODE_PRIVATE));

        overlay = new FrameLayout(this);
        overlay.addView(new Backdrop(this));
        LinearLayout text = new LinearLayout(this);
        text.setOrientation(LinearLayout.VERTICAL);
        heading = line(48, 0xffffffff, "sans-serif-medium");
        detail = line(19, 0xffe3e8f6, "sans-serif");
        detail.setLineSpacing(0, 1.18f);
        text.addView(heading);
        text.addView(detail);
        overlay.addView(text, new FrameLayout.LayoutParams(-1, -2, Gravity.CENTER_VERTICAL));
        overlay.addOnLayoutChangeListener((v, l, t, r, b, ol, ot, or, ob) -> {
            int inset = (r - l) / 11;
            text.setPadding(inset, 0, inset, 0);
        });
        root.addView(overlay);
        setContentView(root);
    }

    private TextView line(int size, int color, String family) {
        TextView view = new TextView(this);
        view.setTextSize(size);
        view.setTypeface(Typeface.create(family, Typeface.NORMAL));
        view.setTextColor(color);
        return view;
    }

    @Override protected void onStart() {
        super.onStart();
        visible = true;
        startReceiver();
    }

    @Override protected void onStop() {
        visible = false;
        stopReceiver();
        super.onStop();
    }

    @Override public void surfaceCreated(SurfaceHolder holder) { startReceiver(); }
    @Override public void surfaceDestroyed(SurfaceHolder holder) { stopReceiver(); }
    @Override public void surfaceChanged(SurfaceHolder holder, int format, int w, int h) {}

    private void startReceiver() {
        if (!visible || receiver != null || !video.getHolder().getSurface().isValid()) return;
        retry = false;
        show(name, "Starting AirPlay…");
        receiver = new Receiver(this, video.getHolder().getSurface(), this);
        receiver.start();
    }

    private void stopReceiver() {
        picture.cancel();
        clearPin();
        if (receiver != null) receiver.close();
        receiver = null;
    }

    private void clearPin() {
        cancelVideoWait();
        overlay.removeCallbacks(expirePin);
        pairing = false;
        heading.setText("");
    }

    private void cancelVideoWait() {
        waitingForVideo = false;
        overlay.removeCallbacks(progress);
        overlay.removeCallbacks(videoTimeout);
    }

    private void show(String title, String instruction) {
        picture.cancel();
        heading.setTextSize(pairing ? 78 : 48);
        heading.setLetterSpacing(pairing ? 0.12f : -0.025f);
        heading.setText(title);
        detail.setText(instruction);
        overlay.setVisibility(View.VISIBLE);
    }

    @Override public void ready(String registeredName) {
        cancelVideoWait();
        name = registeredName;
        // A sender can close its first connection while waiting for the code.
        if (!pairing) show(name, "Open Control Center on your iPhone, iPad, or Mac.\nChoose Screen Mirroring, then select " + name + ".");
    }

    @Override public void pin(String code) {
        clearPin();
        pairing = true;
        show(code, "Enter this AirPlay code on your device.");
        overlay.postDelayed(expirePin, 120_000);
    }

    @Override public void playing() {
        clearPin();
        overlay.setVisibility(View.GONE);
    }

    @Override public void connecting() {
        if (waitingForVideo || overlay.getVisibility() != View.VISIBLE) return;
        waitingForVideo = true;
        pairing = false;
        overlay.removeCallbacks(expirePin);
        // Go straight to the first frame on quick connections. Only the status
        // message is delayed, and repeated video size changes cannot reset the timeout.
        overlay.postDelayed(progress, 450);
        overlay.postDelayed(videoTimeout, 10_000);
    }

    @Override public void size(int width, int height) {
        connecting();
        picture.size(width, height);
    }

    @Override public void failed(String reason) {
        stopReceiver();
        retry = true;
        show("AirPlay unavailable", reason + "\nPress Select to try again.");
    }

    @Override public boolean onKeyDown(int key, KeyEvent event) {
        if (retry && (key == KeyEvent.KEYCODE_DPAD_CENTER || key == KeyEvent.KEYCODE_ENTER)) {
            startReceiver();
            return true;
        }
        if (receiver != null && overlay.getVisibility() == View.GONE
                && picture.handle(key, event)) return true;
        return super.onKeyDown(key, event);
    }
}
