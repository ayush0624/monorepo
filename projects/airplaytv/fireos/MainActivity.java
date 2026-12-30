package com.ayush0624.airplaytv;

import android.app.Activity;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Bundle;
import android.view.Gravity;
import android.widget.LinearLayout;
import android.widget.ImageView;
import android.widget.TextView;

/** First deployment check. No receiver or network permissions yet. */
public final class MainActivity extends Activity {
    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        LinearLayout screen = new LinearLayout(this);
        screen.setOrientation(LinearLayout.VERTICAL);
        screen.setGravity(Gravity.CENTER);
        screen.setBackgroundColor(0xff0b1623);
        ImageView logo = new ImageView(this);
        logo.setImageResource(getApplicationInfo().icon);
        int size = Math.round(96 * getResources().getDisplayMetrics().density);
        screen.addView(logo, size, size);
        screen.addView(line("AirPlayTV installed", 38, 0xff74ebce));
        screen.addView(line("Build " + version() + "    /    " + Build.MODEL
                + "    /    API " + Build.VERSION.SDK_INT, 20, 0xffecf3fa));
        screen.addView(line("Deployment test only. Press Back to exit.", 16, 0xffadbed0));
        setContentView(screen);
    }

    private TextView line(String label, int size, int color) {
        TextView text = new TextView(this);
        text.setText(label);
        text.setTextSize(size);
        text.setTextColor(color);
        text.setGravity(Gravity.CENTER);
        text.setPadding(0, size / 2, 0, size / 2);
        return text;
    }

    private String version() {
        try {
            return getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (PackageManager.NameNotFoundException e) {
            throw new IllegalStateException(e);
        }
    }
}
