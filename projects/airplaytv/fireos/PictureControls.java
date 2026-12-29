package com.ayush0624.airplaytv;

import android.content.SharedPreferences;
import android.graphics.drawable.GradientDrawable;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.SurfaceView;
import android.view.View;
import android.widget.FrameLayout;
import android.widget.TextView;

/** TV-local settings. Preview on the existing surface without renegotiating the stream. */
final class PictureControls {
    private final FrameLayout root;
    private final SurfaceView video;
    private final SharedPreferences settings;
    private final TextView panel;
    private final View border;
    private int width, height, percent;
    private boolean fast;

    PictureControls(FrameLayout root, SurfaceView video, SharedPreferences settings) {
        this.root = root;
        this.video = video;
        this.settings = settings;
        border = new View(root.getContext());
        GradientDrawable outline = new GradientDrawable();
        outline.setStroke(dp(2), 0xff80f3ed);
        border.setBackground(outline);
        border.setVisibility(View.GONE);
        root.addView(border);
        panel = new TextView(root.getContext());
        panel.setTextSize(16);
        panel.setTextColor(0xffffffff);
        panel.setGravity(Gravity.CENTER);
        panel.setLineSpacing(dp(4), 1);
        panel.setPadding(dp(24), dp(14), dp(24), dp(14));
        GradientDrawable background = new GradientDrawable();
        background.setCornerRadius(dp(16));
        background.setColor(0xee101624);
        panel.setBackground(background);
        panel.setVisibility(View.GONE);
        root.addView(panel, new FrameLayout.LayoutParams(-2, -2, Gravity.CENTER));
        root.addOnLayoutChangeListener((v, l, t, r, b, ol, ot, or, ob) -> layout());
        restore();
    }

    private int dp(int value) {
        return Math.round(value * root.getResources().getDisplayMetrics().density);
    }

    private void restore() {
        percent = settings.getInt("picturePercent", 100);
        fast = settings.getBoolean("fastPoll", false);
    }

    boolean fast() { return fast; }

    void size(int width, int height) {
        this.width = width;
        this.height = height;
        layout();
    }

    static float scale(int screenWidth, int screenHeight, int width, int height, int percent) {
        return Math.min(screenWidth / (float) width, screenHeight / (float) height) * (percent / 100f);
    }

    private void layout() {
        if (width <= 0 || height <= 0 || root.getWidth() == 0 || root.getHeight() == 0) return;
        float scale = scale(root.getWidth(), root.getHeight(), width, height, percent);
        int w = Math.round(width * scale);
        int h = Math.round(height * scale);
        if (video.getLayoutParams().width != w || video.getLayoutParams().height != h) {
            video.setLayoutParams(new FrameLayout.LayoutParams(w, h, Gravity.CENTER));
            border.setLayoutParams(new FrameLayout.LayoutParams(w, h, Gravity.CENTER));
        }
    }

    void cancel(Receiver receiver) {
        if (panel.getVisibility() != View.VISIBLE) return;
        restore();
        if (receiver != null) receiver.setFastPolling(fast);
        layout();
        panel.setVisibility(View.GONE);
        border.setVisibility(View.GONE);
    }

    boolean handle(int key, KeyEvent event, Receiver receiver) {
        boolean select = key == KeyEvent.KEYCODE_DPAD_CENTER || key == KeyEvent.KEYCODE_ENTER;
        if (panel.getVisibility() != View.VISIBLE) {
            if (!select) return false;
            if (event.getRepeatCount() != 0) return true;
            panel.setVisibility(View.VISIBLE);
            border.setVisibility(View.VISIBLE);
        } else if (select || key == KeyEvent.KEYCODE_BACK) {
            if (event.getRepeatCount() != 0) return true;
            if (select) settings.edit().putInt("picturePercent", percent).putBoolean("fastPoll", fast).apply();
            cancel(receiver);
            return true;
        } else if (key == KeyEvent.KEYCODE_DPAD_LEFT || key == KeyEvent.KEYCODE_DPAD_RIGHT) {
            percent = Math.max(80, Math.min(100, percent + (key == KeyEvent.KEYCODE_DPAD_LEFT ? -1 : 1)));
            layout();
        } else if (key == KeyEvent.KEYCODE_DPAD_UP || key == KeyEvent.KEYCODE_DPAD_DOWN) {
            fast = key == KeyEvent.KEYCODE_DPAD_UP;
            receiver.setFastPolling(fast);
        } else {
            return false;
        }
        panel.setText("←   Picture size   " + percent + "%   →\n"
                + "↑   Timing   ↓      " + (fast ? "Fast" : "Standard")
                + "\nSelect to save     Back to cancel");
        return true;
    }
}
