package com.ayush0624.airplaytv.app.ui;

import android.content.Context;
import android.graphics.Canvas;
import android.graphics.LinearGradient;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RadialGradient;
import android.graphics.Shader;
import android.view.View;

import java.util.Random;

/** A static twilight panorama. The valley opens toward the light, away from the text. */
public final class Backdrop extends View {
    private static final int WIDTH = 1920;
    private static final int HEIGHT = 1080;
    private static final Shader.TileMode CLAMP = Shader.TileMode.CLAMP;

    private final Paint sky = gradient(new LinearGradient(0, 0, 0, 720,
            new int[] {0xff0b1431, 0xff344675, 0xff927ea9, 0xfff6ae97},
            new float[] {0, .43f, .76f, 1}, CLAMP));
    private final Paint afterglow = gradient(new RadialGradient(1430, 655, 690,
            new int[] {0xffffdaa8, 0x99ff9f83, 0x30dd7b9c, 0x00dd7b9c},
            new float[] {0, .28f, .62f, 1}, CLAMP));
    private final Paint shade = gradient(new LinearGradient(0, 0, 1430, 0,
            new int[] {0xf0081126, 0xd60a142d, 0x000a142d},
            new float[] {0, .45f, 1}, CLAMP));
    private final Paint stars = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Path skyLights = new Path();
    private final Ridge[] ridges;

    public Backdrop(Context context) {
        super(context);
        Random random = new Random(24);
        stars.setColor(0x85fff6e5);
        for (int i = 0; i < 85; i++) {
            skyLights.addCircle(random.nextFloat() * WIDTH, random.nextFloat() * 345,
                    .55f + random.nextFloat(), Path.Direction.CW);
        }
        ridges = new Ridge[] {
            new Ridge(random, 0xff846c91, 0xffdf9f9b,
                    490, 825, 635, 990, 578, 1075, 613, 1165, 551, 1270, 628,
                    1350, 614, 1445, 664, 1540, 583, 1595, 601, 1800, 506, WIDTH, 515),
            new Ridge(random, 0xff514f7d, 0xffa77c99,
                    670, 740, 595, 902, 715, 995, 687, 1130, 745, 1300, 686,
                    1350, 700, 1500, 655, 1570, 671, 1710, 568, 1745, 579,
                    1830, 488, 1870, 514, WIDTH, 462),
            new Ridge(random, 0xff303962, 0xff67628c,
                    735, 550, 570, 850, 656, 900, 640, 1125, 754, 1320, 779,
                    1510, 859, 1690, 800, WIDTH, 846),
            new Ridge(random, 0xff192745, 0xff3e4169,
                    860, 650, 928, 990, 845, 1130, 866, 1360, 780, 1470, 765,
                    1630, 687, 1770, 658, WIDTH, 573),
            new Ridge(random, 0xff142039, 0xff080f23,
                    635, 470, 780, 765, 811, 1080, 943, 1250, 972,
                    1465, 932, 1570, 870, 1770, 826, WIDTH, 730)
        };
    }

    private static Paint gradient(Shader shader) {
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG | Paint.DITHER_FLAG);
        paint.setShader(shader);
        return paint;
    }

    @Override protected void onDraw(Canvas canvas) {
        canvas.save();
        canvas.scale(getWidth() / (float) WIDTH, getHeight() / (float) HEIGHT);
        canvas.drawPaint(sky);
        canvas.drawPath(skyLights, stars);
        canvas.drawPaint(afterglow);
        for (Ridge ridge : ridges) canvas.drawPath(ridge.shape, ridge.paint);
        canvas.drawPaint(shade);
        canvas.restore();
    }

    private static final class Ridge {
        final Path shape = new Path();
        final Paint paint;

        Ridge(Random random, int high, int low, int initialY, int... points) {
            int x = 0;
            int y = initialY;
            shape.moveTo(x, y);
            for (int i = 0; i < points.length; i += 2) {
                segment(random, x, y, points[i], points[i + 1]);
                x = points[i];
                y = points[i + 1];
            }
            shape.lineTo(WIDTH, HEIGHT);
            shape.lineTo(0, HEIGHT);
            shape.close();
            paint = gradient(new LinearGradient(0, 510, 0, HEIGHT, high, low, CLAMP));
        }

        // Subdivide the silhouette once at construction so each draw reuses the same contours.
        private void segment(Random random, int x, float y, int endX, float endY) {
            if (endX - x <= 5) {
                shape.lineTo(endX, endY);
                return;
            }
            int midX = (x + endX) / 2;
            float midY = (y + endY) / 2 + (random.nextFloat() - .5f) * (endX - x) * .23f;
            segment(random, x, y, midX, midY);
            segment(random, midX, midY, endX, endY);
        }
    }
}
