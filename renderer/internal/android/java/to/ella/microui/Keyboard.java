package to.ella.microui;

import android.annotation.TargetApi;
import android.graphics.Insets;
import android.os.CancellationSignal;
import android.view.MotionEvent;
import android.view.VelocityTracker;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsAnimation;
import android.view.WindowInsetsAnimationControlListener;
import android.view.WindowInsetsAnimationController;
import android.view.WindowInsetsController;
import android.view.animation.LinearInterpolator;
import java.util.List;

/** Moves the UI with the on-screen keyboard, and the keyboard with a finger. Needs Android 11. */
@TargetApi(30)
final class Keyboard {
    private Keyboard() {}

    /** The keyboard is on its way somewhere, and reporting where it is. */
    static boolean moving;

    static int height(WindowInsets in) {
        return in.getInsets(WindowInsets.Type.ime()).bottom;
    }

    /** Reports where the keyboard is at every step of its coming and going. */
    static void follow(View surface) {
        surface.setWindowInsetsAnimationCallback(
                new WindowInsetsAnimation.Callback(WindowInsetsAnimation.Callback.DISPATCH_MODE_STOP) {
                    private boolean ours(WindowInsetsAnimation a) {
                        return (a.getTypeMask() & WindowInsets.Type.ime()) != 0;
                    }

                    @Override
                    public void onPrepare(WindowInsetsAnimation a) {
                        moving |= ours(a);
                    }

                    @Override
                    public WindowInsets onProgress(WindowInsets in, List<WindowInsetsAnimation> running) {
                        if (moving) {
                            Host.keyboard(height(in));
                        }
                        return in;
                    }

                    @Override
                    public void onEnd(WindowInsetsAnimation a) {
                        if (ours(a)) {
                            moving = false;
                            WindowInsets in = surface.getRootWindowInsets();
                            if (in != null) {
                                Host.keyboard(height(in));
                            }
                        }
                    }
                });
    }

    /** A touch that may come to drag the keyboard. */
    static final class Drag {
        private final View view;
        private final int full; // the keyboard's height when it began
        private final VelocityTracker velocity = VelocityTracker.obtain();
        private final CancellationSignal cancel = new CancellationSignal();
        private WindowInsetsAnimationController controller;
        private boolean asked, over, began;
        private float lastY, grabbedAt;

        Drag(View view) {
            this.view = view;
            WindowInsets in = view.getRootWindowInsets();
            full = in == null || moving ? 0 : height(in);
        }

        /** Reports, once, that the touch has become a drag of the keyboard. */
        boolean justBegan() {
            boolean b = began;
            began = false;
            return b;
        }

        /** Handles a touch event, reporting whether it is a drag of the keyboard. */
        boolean handle(MotionEvent e) {
            if (full <= 0 || over) {
                return false;
            }
            velocity.addMovement(e);
            float y = e.getRawY();
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    lastY = y;
                    return false;
                case MotionEvent.ACTION_MOVE:
                    boolean down = y > lastY;
                    lastY = y;
                    if (!asked) {
                        int[] at = new int[2];
                        Host.surface.getLocationOnScreen(at);
                        // As of a text field's height above it.
                        float top = at[1] + Host.surface.getHeight() - full - Views.px(56);
                        if (!down || y < top) {
                            return false;
                        }
                        grabbedAt = y;
                        ask();
                        began = asked;
                        return asked;
                    }
                    move();
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    over = true;
                    if (!asked) {
                        velocity.recycle();
                        return false;
                    }
                    velocity.computeCurrentVelocity(1000);
                    float speed = velocity.getYVelocity();
                    velocity.recycle();
                    finish(Math.abs(speed) > Views.px(400) ? speed < 0 : inset() > full / 2);
                    return true;
                default:
                    return asked;
            }
        }

        private int inset() {
            return Math.round(Math.max(0, Math.min(full, full - (lastY - grabbedAt))));
        }

        private void ask() {
            WindowInsetsController c = view.getWindowInsetsController();
            if (c == null) {
                return;
            }
            asked = true;
            c.controlWindowInsetsAnimation(
                    WindowInsets.Type.ime(), -1, new LinearInterpolator(), cancel,
                    new WindowInsetsAnimationControlListener() {
                        @Override
                        public void onReady(WindowInsetsAnimationController ready, int types) {
                            controller = ready;
                            if (over) {
                                finish(inset() > full / 2); // it was let go of meanwhile
                            } else {
                                move();
                            }
                        }

                        @Override
                        public void onFinished(WindowInsetsAnimationController c) {
                            controller = null;
                        }

                        @Override
                        public void onCancelled(WindowInsetsAnimationController c) {
                            controller = null;
                        }
                    });
        }

        private void move() {
            if (controller != null && controller.isReady()) {
                controller.setInsetsAndAlpha(Insets.of(0, 0, 0, inset()), 1, 0);
            }
        }

        /** Lets go of the keyboard, to come back up or go away. */
        private void finish(boolean up) {
            WindowInsetsAnimationController c = controller;
            if (c == null || !c.isReady()) {
                return;
            }
            int from = c.getCurrentInsets().bottom, to = up ? full : 0;
            android.animation.ValueAnimator a = android.animation.ValueAnimator.ofInt(from, to);
            a.setDuration(Math.max(60, 250L * Math.abs(to - from) / Math.max(full, 1)));
            a.addUpdateListener(
                    v -> {
                        if (c.isReady()) {
                            c.setInsetsAndAlpha(Insets.of(0, 0, 0, (int) v.getAnimatedValue()), 1, 0);
                        }
                    });
            a.addListener(
                    new android.animation.AnimatorListenerAdapter() {
                        @Override
                        public void onAnimationEnd(android.animation.Animator animation) {
                            if (c.isReady()) {
                                c.finish(up);
                            }
                            if (!up) {
                                Host.leaveField();
                            }
                        }
                    });
            a.start();
        }
    }
}
