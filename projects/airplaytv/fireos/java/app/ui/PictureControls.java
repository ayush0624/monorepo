package com.ayush0624.airplaytv.app.ui;

import android.content.SharedPreferences;
import android.graphics.drawable.GradientDrawable;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.SurfaceView;
import android.view.View;
import android.widget.FrameLayout;
import android.widget.TextView;

import com.ayush0624.airplaytv.ui.PictureSize;

/** TV-local settings. Preview on the existing surface without renegotiating the stream. */
public final class PictureControls {
    private final FrameLayout root;
    private final SurfaceView video;
    private final SharedPreferences settings;
    private final TextView panel;
    private final View border;
    private int width, height;
    private PictureSize preview;

    public PictureControls(FrameLayout root, SurfaceView video, SharedPreferences settings) {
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
        preview = new PictureSize(settings.getInt("picturePercent", PictureSize.FULL));
    }

    public void size(int width, int height) {
        this.width = width;
        this.height = height;
        layout();
    }

    private void layout() {
        PictureSize.Bounds bounds = preview.fit(root.getWidth(), root.getHeight(), width, height);
        if (bounds == null) return;
        int w = bounds.width;
        int h = bounds.height;
        if (video.getLayoutParams().width != w || video.getLayoutParams().height != h) {
            video.setLayoutParams(new FrameLayout.LayoutParams(w, h, Gravity.CENTER));
            border.setLayoutParams(new FrameLayout.LayoutParams(w, h, Gravity.CENTER));
        }
    }

    public void cancel() {
        if (panel.getVisibility() != View.VISIBLE) return;
        restore();
        layout();
        panel.setVisibility(View.GONE);
        border.setVisibility(View.GONE);
    }

    public boolean handle(int key, KeyEvent event) {
        boolean select = key == KeyEvent.KEYCODE_DPAD_CENTER || key == KeyEvent.KEYCODE_ENTER;
        if (panel.getVisibility() != View.VISIBLE) {
            if (!select) return false;
            if (event.getRepeatCount() != 0) return true;
            panel.setVisibility(View.VISIBLE);
            border.setVisibility(View.VISIBLE);
        } else if (select || key == KeyEvent.KEYCODE_BACK) {
            if (event.getRepeatCount() != 0) return true;
            if (select) settings.edit().putInt("picturePercent", preview.percent()).apply();
            cancel();
            return true;
        } else if (key == KeyEvent.KEYCODE_DPAD_LEFT || key == KeyEvent.KEYCODE_DPAD_RIGHT) {
            preview.adjust(key == KeyEvent.KEYCODE_DPAD_LEFT ? -1 : 1);
            layout();
        } else {
            return false;
        }
        panel.setText("←   Picture size   " + preview.percent() + "%   →"
                + "\nSelect to save     Back to cancel");
        return true;
    }
}
