package to.ella.microui;

import android.animation.ValueAnimator;
import android.annotation.SuppressLint;
import android.app.DatePickerDialog;
import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Matrix;
import android.graphics.Outline;
import android.graphics.Paint;
import android.graphics.Rect;
import android.graphics.drawable.Animatable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.RippleDrawable;
import android.graphics.drawable.StateListDrawable;
import android.os.Build;
import android.text.Editable;
import android.text.InputType;
import android.text.TextUtils;
import android.text.TextWatcher;
import android.util.TypedValue;
import android.view.GestureDetector;
import android.view.Gravity;
import android.view.HapticFeedbackConstants;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.ScaleGestureDetector;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.ViewGroup;
import android.view.ViewOutlineProvider;
import android.view.ViewParent;
import android.view.ViewPropertyAnimator;
import android.view.WindowInsets;
import android.view.accessibility.AccessibilityNodeInfo;
import android.view.animation.PathInterpolator;
import android.view.inputmethod.BaseInputConnection;
import android.view.inputmethod.EditorInfo;
import android.widget.Button;
import android.widget.EditText;
import android.widget.HorizontalScrollView;
import android.widget.ImageView;
import android.widget.OverScroller;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.SeekBar;
import java.nio.ByteBuffer;
import java.util.Locale;

/** The views that stand for scene nodes. */
final class Views {
    private static final int FRAME = 1, CLIP = 1 << 1, TEXT = 1 << 2, FONT = 1 << 3, INK = 1 << 4;
    private static final int FILL = 1 << 5, RADIUS = 1 << 6, STATE = 1 << 7, ICON = 1 << 8;
    private static final int CONTENT = 1 << 9, SCROLL = 1 << 10;
    private static final int PAD = 1 << 11, HINT = 1 << 12, TRAITS = 1 << 13, ACCENT = 1 << 14;

    private static final int SHADOW = 1 << 15, POSE = 1 << 16, MOTION = 1 << 17, IMAGE = 1 << 18, VALUE = 1 << 19, TOUCH = 1 << 20;

    private static final int NO_CORRECT = 1 << 16, PASSWORD = 1 << 17;
    private static final int READ_ONLY = 1 << 18, SELECT_ON_FOCUS = 1 << 19;

    private Views() {}

    /** The view being dragged about, if any. */
    static Pane lifted;

    /** A view of a scene node. Views of removed nodes have slot -1. */
    interface Node {
        void setSlot(int slot);

        /** Reads the properties in mask from ops. */
        void props(int mask, ByteBuffer ops);
    }

    static View create(Context c, int kind, int slot) {
        Node n;
        switch (kind) {
            case Host.KIND_SCROLL:
                n = new Scroller(c);
                break;
            case Host.KIND_BUTTON:
                n = new PushButton(c);
                break;
            case Host.KIND_BOX:
                n = new Box(c);
                break;
            case Host.KIND_FIELD:
            case Host.KIND_AREA:
                n = new Field(c, kind == Host.KIND_AREA);
                break;
            case Host.KIND_SLIDER:
                n = new Slider(c);
                break;
            case Host.KIND_DATE:
                n = new DateField(c);
                break;
            case Host.KIND_IMAGE:
                n = new Picture(c);
                break;
            case Host.KIND_ZOOM:
                n = new Zoom(c);
                break;
            case Host.KIND_VIEW:
                n = new Pane(c);
                break;
            case Host.KIND_TEXT:
                n = new Text(c);
                break;
            case Host.KIND_ICON:
                n = new Icon(c);
                break;
            default:
                // Unclipped groups do clip here: they cover their children
                // anyway, and Android derives what accessibility services
                // can see from it.
                n = new Group(c);
        }
        n.setSlot(slot);
        ((View) n).setLayoutParams(new Place());
        return (View) n;
    }

    /** Converts layout units to the nearest pixel. */
    static int px(int dp) {
        return Math.round(dp * Host.density);
    }

    /** Where a view goes in its Group. Rounding edges, not sizes, leaves no gaps between views. */
    static final class Place extends ViewGroup.LayoutParams {
        int left, top, right, bottom;

        Place() {
            super(0, 0);
        }

        /** Reads a frame property, returning whether it changes the view's size in pixels. */
        boolean read(ByteBuffer ops) {
            int x = ops.getInt(), y = ops.getInt(), w = ops.getInt(), h = ops.getInt();
            left = px(x);
            top = px(y);
            right = px(x + w);
            bottom = px(y + h);
            boolean resized = width != right - left || height != bottom - top;
            width = right - left;
            height = bottom - top;
            return resized;
        }
    }

    /** Moves v to its updated Place. */
    private static void place(View v) {
        v.requestLayout();
    }

    /** A container that puts each child where its Place says. */
    static class Group extends ViewGroup implements Node {
        int slot;

        Group(Context c) {
            super(c);
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & STATE) != 0) {
                setInert((ops.getInt() & Host.INERT) != 0);
            }
        }

        private boolean inert;

        /** Ignores the user, or not. */
        void setInert(boolean on) {
            inert = on;
            setImportantForAccessibility(
                    on ? IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS : IMPORTANT_FOR_ACCESSIBILITY_AUTO);
        }

        @Override
        public boolean dispatchTouchEvent(MotionEvent e) {
            return !inert && super.dispatchTouchEvent(e);
        }

        /** Plays the exit animation, if there is one, and then goes. */
        void exit(int ms) {
            setInert(true);
            postDelayed(
                    () -> {
                        if (getParent() != null) {
                            ((ViewGroup) getParent()).removeView(this);
                        }
                    },
                    ms);
        }

        @Override
        protected void onMeasure(int wSpec, int hSpec) {
            for (int i = 0; i < getChildCount(); i++) {
                View v = getChildAt(i);
                Place p = (Place) v.getLayoutParams();
                v.measure(
                        MeasureSpec.makeMeasureSpec(p.width, MeasureSpec.EXACTLY),
                        MeasureSpec.makeMeasureSpec(p.height, MeasureSpec.EXACTLY));
            }
            setMeasuredDimension(MeasureSpec.getSize(wSpec), MeasureSpec.getSize(hSpec));
        }

        @Override
        protected void onLayout(boolean changed, int l, int t, int r, int b) {
            for (int i = 0; i < getChildCount(); i++) {
                View v = getChildAt(i);
                Place p = (Place) v.getLayoutParams();
                v.layout(p.left, p.top, p.right, p.bottom);
            }
        }

        /** Moves child v to just before another, or to the end. It keeps the focus if it has it. */
        void move(View v, View before) {
            detachViewFromParent(v);
            attachViewToParent(v, before == null ? -1 : indexOfChild(before), v.getLayoutParams());
            requestLayout();
            invalidate();
        }

        private static final int[] here = new int[2], origin = new int[2];

        /** Whether this makes something of being dragged. */
        boolean handles() {
            return false;
        }

        /** Whether this is in something that can be pressed. */
        private boolean inPressable() {
            for (ViewParent p = getParent(); p instanceof View; p = p.getParent()) {
                if (((View) p).isClickable() || ((View) p).isLongClickable()) {
                    return true;
                }
            }
            return false;
        }

        /**
         * Touches nothing else wanted go to what this is in that can be pressed or, if nothing can,
         * to Go as a pointer.
         */
        @Override
        @SuppressLint("ClickableViewAccessibility")
        public boolean onTouchEvent(MotionEvent e) {
            if (isClickable() || isLongClickable()) {
                return super.onTouchEvent(e); // a press
            }
            if (!handles() && inPressable()) {
                return false;
            }
            int kind;
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    kind = Host.EV_DOWN;
                    break;
                case MotionEvent.ACTION_MOVE:
                    kind = Host.EV_MOVE;
                    break;
                case MotionEvent.ACTION_UP:
                    Host.dismiss();
                    kind = Host.EV_UP;
                    break;
                case MotionEvent.ACTION_CANCEL:
                    kind = Host.EV_UP;
                    break;
                default:
                    return true;
            }
            getLocationInWindow(here);
            Host.surface.getLocationInWindow(origin);
            float x = e.getX() + here[0] - origin[0], y = e.getY() + here[1] - origin[1];
            Host.nativeEvent(kind, 0, x / Host.density, y / Host.density, 1, 0, 0, 0);
            return true;
        }
    }

    /** The root. */
    static final class Surface extends Group {
        WindowInsets insets;

        Surface(Context c) {
            super(c);
            // Hold the focus whenever no field does. Android would otherwise
            // give it to the first field there is, raising the keyboard.
            setFocusableInTouchMode(true);
            setDescendantFocusability(FOCUS_BEFORE_DESCENDANTS);
            if (Build.VERSION.SDK_INT >= 26) {
                setDefaultFocusHighlightEnabled(false);
            }
        }

        /**
         * Draws what is on the surface in order. Android draws whatever casts a larger shadow on
         * top, so everything is raised at least as far as what is beneath it.
         */
        void stack() {
            float top = 0;
            for (int i = 0; i < getChildCount(); i++) {
                View v = getChildAt(i);
                top = Math.max(top, v.getElevation());
                v.setTranslationZ(top - v.getElevation());
            }
        }

        @Override
        protected void onSizeChanged(int w, int h, int oldW, int oldH) {
            super.onSizeChanged(w, h, oldW, oldH);
            Host.viewport();
        }
    }

    /** The inside of a Scroller, as large as what is in it. */
    static final class Content extends Group {
        int width, height; // pixels

        Content(Context c) {
            super(c);
        }

        @Override
        protected void onMeasure(int wSpec, int hSpec) {
            super.onMeasure(wSpec, hSpec);
            // Scroll views need a fling to be able to reach the far edge, and
            // touches beyond short content to land somewhere. So it is at
            // least as large as the scroll view: the size its frame gives
            // it, not its measured one, which the scroll view sets only after
            // measuring this. Measured first with none, this would be only as
            // wide as the content Go reported, and clip off what is drawn
            // beyond the views that make it up.
            View frame = (View) getParent();
            View viewport = (View) frame.getParent();
            int w = viewport.getMeasuredWidth(), h = viewport.getMeasuredHeight();
            if (viewport.getLayoutParams() instanceof Place) {
                Place p = (Place) viewport.getLayoutParams();
                w = Math.max(w, p.width);
                h = Math.max(h, p.height);
            }
            setMeasuredDimension(Math.max(width, w), Math.max(height, h));
        }
    }

    /**
     * A native scroll view. Android scrolls vertically and horizontally with different views, so
     * this is one inside the other.
     */
    static final class Scroller extends ScrollView implements Node {
        private int slot;
        final Content content;
        private final Horizontal across;
        private int wantX = -1, wantY = -1; // offset to apply once laid out

        private final class Horizontal extends HorizontalScrollView {
            Horizontal(Context c) {
                super(c);
            }

            private boolean wide() {
                return canScrollHorizontally(1) || canScrollHorizontally(-1);
            }

            // Left to itself, it takes every sideways drag, even with nothing
            // to scroll, and at the end of one moves the focus to some field.
            @Override
            public boolean onInterceptTouchEvent(MotionEvent e) {
                return wide() && super.onInterceptTouchEvent(e);
            }

            @Override
            @SuppressLint("ClickableViewAccessibility")
            public boolean onTouchEvent(MotionEvent e) {
                return wide() && super.onTouchEvent(e);
            }

            @Override
            public void fling(int speed) {
                View focused = findFocus();
                super.fling(speed);
                if (focused == null && findFocus() != null) {
                    Host.surface.requestFocus();
                }
            }

            @Override
            protected void measureChild(View v, int wSpec, int hSpec) {
                int any = MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED);
                v.measure(any, any);
            }

            @Override
            protected void measureChildWithMargins(View v, int w, int wu, int h, int hu) {
                measureChild(v, w, h);
            }

            @Override
            protected void onScrollChanged(int l, int t, int oldL, int oldT) {
                super.onScrollChanged(l, t, oldL, oldT);
                report();
            }
        }

        Scroller(Context c) {
            super(c);
            content = new Content(c);
            across = new Horizontal(c);
            across.setHorizontalScrollBarEnabled(false);
            across.setOverScrollMode(OVER_SCROLL_IF_CONTENT_SCROLLS);
            across.addView(content, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));
            addView(across, new LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT));
            setOverScrollMode(OVER_SCROLL_IF_CONTENT_SCROLLS);
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        private boolean applying;

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & CONTENT) != 0) {
                content.width = px(ops.getInt());
                content.height = px(ops.getInt());
                content.requestLayout();
            }
            if ((mask & SCROLL) != 0) {
                wantX = px(ops.getInt());
                wantY = px(ops.getInt());
                requestLayout(); // content may not be that large yet
            }
        }

        @Override
        protected void onLayout(boolean changed, int l, int t, int r, int b) {
            super.onLayout(changed, l, t, r, b);
            if (wantY >= 0) {
                int x = wantX, y = wantY;
                wantX = wantY = -1;
                // Go asked for this offset; only tell it if it did not get it.
                applying = true;
                across.scrollTo(x, 0);
                scrollTo(0, y);
                applying = false;
                if (across.getScrollX() != x || getScrollY() != y) {
                    report();
                }
            }
        }

        @Override
        protected void onScrollChanged(int l, int t, int oldL, int oldT) {
            super.onScrollChanged(l, t, oldL, oldT);
            report();
        }

        private void report() {
            if (slot > 0 && !applying && wantY < 0) {
                Host.nativeEvent(
                        Host.EV_SCROLL, slot, across.getScrollX() / Host.density,
                        getScrollY() / Host.density, 0, 0, 0, 0);
            }
        }

        private Object drag; // the Keyboard.Drag of a touch, on Android versions that have it

        // Dragging down over the keyboard takes it along.
        @Override
        public boolean dispatchTouchEvent(MotionEvent e) {
            if (Build.VERSION.SDK_INT >= 30) {
                if (e.getActionMasked() == MotionEvent.ACTION_DOWN) {
                    drag = new Keyboard.Drag(this);
                }
                if (drag != null && ((Keyboard.Drag) drag).handle(e)) {
                    if (e.getActionMasked() == MotionEvent.ACTION_MOVE && ((Keyboard.Drag) drag).justBegan()) {
                        MotionEvent cancel = MotionEvent.obtain(e);
                        cancel.setAction(MotionEvent.ACTION_CANCEL);
                        super.dispatchTouchEvent(cancel);
                        cancel.recycle();
                    }
                    return true;
                }
            }
            return super.dispatchTouchEvent(e);
        }

        // Containers may nest, so let an inner list take the drags that start on it.
        @Override
        public boolean onInterceptTouchEvent(MotionEvent e) {
            if (e.getActionMasked() == MotionEvent.ACTION_DOWN && canScrollVertically(1) | canScrollVertically(-1)) {
                getParent().requestDisallowInterceptTouchEvent(true);
            }
            return super.onInterceptTouchEvent(e);
        }
    }

    /** A filled rectangle. */
    static final class Box extends View implements Node {
        Box(Context c) {
            super(c);
        }

        @Override
        public void setSlot(int s) {}

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & INK) != 0) {
                setBackgroundColor(ops.getInt());
            }
        }
    }

    /** A view that may be partly clipped off. */
    private abstract static class Clipped extends View implements Node {
        final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private int l, t, r, b;

        Clipped(Context c) {
            super(c);
        }

        @Override
        public void setSlot(int s) {}

        void readFrame(ByteBuffer ops) {
            ((Place) getLayoutParams()).read(ops);
            place(this);
        }

        void readClip(ByteBuffer ops) {
            l = px(ops.getInt());
            t = px(ops.getInt());
            r = px(ops.getInt());
            b = px(ops.getInt());
        }

        /** Clips the canvas, if need be. */
        void clip(Canvas c) {
            if ((l | t | r | b) != 0) {
                c.clipRect(l, t, getWidth() - r, getHeight() - b);
            }
        }
    }

    /** A line of text. Far lighter than a TextView, and drawn by the Paint that measured it. */
    static final class Text extends Clipped {
        private String text = "";
        private Host.Font font;

        Text(Context c) {
            super(c);
            setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_YES);
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                readFrame(ops);
            }
            if ((mask & CLIP) != 0) {
                readClip(ops);
            }
            if ((mask & TEXT) != 0) {
                text = Host.readText(ops);
                setContentDescription(text);
            }
            if ((mask & FONT) != 0) {
                font = Host.readFont(ops);
                paint.set(font.paint);
                paint.setColor(ink);
            }
            if ((mask & INK) != 0) {
                paint.setColor(ink = ops.getInt());
            }
            invalidate();
        }

        private int ink;

        @Override
        protected void onDraw(Canvas c) {
            clip(c);
            c.drawText(text, 0, font.ascent, paint);
        }

        @Override
        public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
            super.onInitializeAccessibilityNodeInfo(info);
            info.setClassName("android.widget.TextView");
            info.setText(text);
        }
    }

    /** A built-in icon. */
    static final class Icon extends Clipped {
        private Host.IconPath icon;

        Icon(Context c) {
            super(c);
            setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
            paint.setStrokeCap(Paint.Cap.ROUND);
            paint.setStrokeJoin(Paint.Join.ROUND);
            paint.setStrokeWidth(2);
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                readFrame(ops);
            }
            if ((mask & CLIP) != 0) {
                readClip(ops);
            }
            if ((mask & INK) != 0) {
                paint.setColor(ops.getInt());
            }
            if ((mask & ICON) != 0) {
                icon = Host.icons.get(ops.getInt());
                paint.setStyle(icon != null && icon.solid ? Paint.Style.FILL : Paint.Style.STROKE);
            }
            invalidate();
        }

        @Override
        protected void onDraw(Canvas c) {
            clip(c);
            float s = Math.min(getWidth(), getHeight()) / 24f;
            c.translate((getWidth() - 24 * s) / 2, (getHeight() - 24 * s) / 2);
            c.scale(s, s);
            if (icon != null) {
                c.drawPath(icon.path, paint);
            }
        }
    }

    /** A push button. */
    static final class PushButton extends Button implements Node {
        private int slot, ink, fill, hover, press, line, radius, state, pad;
        private Host.Font font;
        private boolean themed; // as styled so far
        private boolean styled;
        private Drawable spinner;

        PushButton(Context c) {
            super(c);
            setOnClickListener(
                    v -> {
                        if (slot < 0 || loading()) {
                            return;
                        }
                        int[] here = new int[2], origin = new int[2];
                        getLocationInWindow(here);
                        Host.surface.getLocationInWindow(origin);
                        Host.nativeEvent(
                                Host.EV_ACTION, slot,
                                (here[0] - origin[0] + touchX) / Host.density,
                                (here[1] - origin[1] + touchY) / Host.density, 1, 0, 0, 0);
                    });
        }

        private float touchX, touchY;

        @Override
        @SuppressLint("ClickableViewAccessibility")
        public boolean onTouchEvent(MotionEvent e) {
            if (loading()) {
                return true; // swallow the press
            }
            touchX = e.getX();
            touchY = e.getY();
            return super.onTouchEvent(e);
        }

        private boolean loading() {
            return (state & Host.LOADING) != 0;
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                if (((Place) getLayoutParams()).read(ops)) {
                    mask |= RADIUS << 16; // a pill's corners depend on its size
                }
                place(this);
            }
            if ((mask & TEXT) != 0) {
                setText(Host.readText(ops));
            }
            if ((mask & FONT) != 0) {
                font = Host.readFont(ops);
            }
            if ((mask & INK) != 0) {
                ink = ops.getInt();
            }
            if ((mask & FILL) != 0) {
                fill = ops.getInt();
                hover = ops.getInt();
                press = ops.getInt();
                line = ops.getInt();
            }
            if ((mask & RADIUS) != 0) {
                radius = ops.getInt();
            }
            if ((mask & STATE) != 0) {
                state = ops.getInt();
            }
            if ((mask & PAD) != 0) {
                pad = ops.getInt();
            }
            restyle(mask);
        }

        private void restyle(int mask) {
            boolean want = (state & Host.PLATFORM_LOOK) == 0;
            boolean all = !styled || want != themed;
            styled = true;
            themed = want;

            setEnabled((state & Host.DISABLED) == 0);
            if (all) {
                if (themed) {
                    setAllCaps(false);
                    setMinWidth(0);
                    setMinHeight(0);
                    setMinimumWidth(0);
                    setMinimumHeight(0);
                    setStateListAnimator(null); // no shadow
                    setElevation(0);
                    setMaxLines(1);
                    setEllipsize(TextUtils.TruncateAt.END);
                    setIncludeFontPadding(false);
                } else {
                    // What a Button made from scratch would have.
                    Button b = new Button(getContext());
                    setBackground(b.getBackground());
                    setTextColor(b.getTextColors());
                    setTypeface(b.getTypeface());
                    setTextSize(TypedValue.COMPLEX_UNIT_PX, b.getTextSize());
                    setTransformationMethod(b.getTransformationMethod());
                    setStateListAnimator(b.getStateListAnimator());
                    setElevation(b.getElevation());
                    setAlpha(1);
                }
            }
            if (themed) {
                if (all || (mask & (FILL | RADIUS | RADIUS << 16)) != 0) {
                    setBackground(background());
                }
                if (all || (mask & FONT) != 0) {
                    setTypeface(font.paint.getTypeface());
                    setTextSize(TypedValue.COMPLEX_UNIT_PX, font.paint.getTextSize());
                }
                setTextColor(ink);
                setAlpha(isEnabled() ? 1 : 0.45f);
            }
            int h = (state & Host.CENTER) != 0 ? Gravity.CENTER_HORIZONTAL
                    : (state & Host.RIGHT) != 0 ? Gravity.RIGHT : Gravity.LEFT;
            setGravity(h | Gravity.CENTER_VERTICAL);

            if (loading() && spinner == null) {
                // The platform's own animation, which runs on the render thread.
                spinner = new ProgressBar(getContext()).getIndeterminateDrawable().mutate();
                int size = px(20);
                spinner.setBounds(0, 0, size, size);
                spinner.setCallback(this);
                ((Animatable) spinner).start();
            } else if (!loading() && spinner != null) {
                ((Animatable) spinner).stop();
                spinner.setCallback(null);
                spinner = null;
            }
            if (spinner != null) {
                spinner.setTint(themed ? ink : getCurrentTextColor());
            }
            padForSpinner();
            invalidate();
        }

        /** Makes room for the spinner, so that it and the text are aligned as one. */
        private void padForSpinner() {
            int pad = px(this.pad), room = spinner == null ? 0 : px(20) + (getText().length() > 0 ? px(8) : 0);
            setPadding(pad + room, 0, pad, 0);
        }

        @Override
        protected boolean verifyDrawable(Drawable d) {
            return d == spinner || super.verifyDrawable(d);
        }

        @Override
        protected void onDraw(Canvas c) {
            super.onDraw(c);
            if (spinner == null) {
                return;
            }
            float text = Math.min(getPaint().measureText(getText().toString()), getWidth() - getPaddingLeft() - getPaddingRight());
            float x = getPaddingLeft(); // of the text
            float space = getWidth() - getPaddingLeft() - getPaddingRight();
            if ((state & Host.CENTER) != 0) {
                x += (space - text) / 2;
            } else if ((state & Host.RIGHT) != 0) {
                x += space - text;
            }
            int room = getPaddingLeft() - px(pad);
            c.save();
            // A TextView scrolls to align its text, which is not for us.
            c.translate(getScrollX() + x - room, getScrollY() + (getHeight() - px(20)) / 2f);
            spinner.draw(c);
            c.restore();
        }

        private Drawable background() {
            StateListDrawable s = new StateListDrawable();
            s.addState(new int[] {android.R.attr.state_hovered}, shape(hover));
            s.addState(new int[] {}, shape(fill));
            return new RippleDrawable(ColorStateList.valueOf(press), s, shape(0xff000000));
        }

        private GradientDrawable shape(int color) {
            Place p = (Place) getLayoutParams();
            GradientDrawable g = new GradientDrawable();
            g.setColor(color);
            g.setCornerRadius(Math.min(px(radius), Math.min(p.width, p.height) / 2f));
            if (line >>> 24 != 0) {
                g.setStroke(px(1), line);
            }
            return g;
        }
    }

    /** A text field, of one line or (an area) several. */
    static final class Field extends EditText implements Node {
        private final boolean area;
        private int slot, ink, fill, hover, press, line, radius, state, pad, traits, caret, selection;
        private Host.Font font;
        private boolean themed; // as styled so far
        private boolean styled;
        private boolean showing; // the program, not the user, is changing the text

        Field(Context c, boolean area) {
            super(c);
            this.area = area;
            addTextChangedListener(
                    new TextWatcher() {
                        @Override
                        public void beforeTextChanged(CharSequence s, int at, int n, int after) {}

                        @Override
                        public void onTextChanged(CharSequence s, int at, int before, int n) {}

                        @Override
                        public void afterTextChanged(Editable e) {
                            if (!showing && slot > 0) {
                                Host.nativeEdit(slot, e.toString());
                            }
                        }
                    });
            setOnEditorActionListener(
                    (v, action, e) -> {
                        if (area) {
                            return false; // Return starts a new line
                        }
                        // A hardware key arrives as a press and a release.
                        if (slot > 0 && (e == null || e.getAction() == KeyEvent.ACTION_DOWN)) {
                            submit();
                        }
                        return true;
                    });
        }

        private void submit() {
            int[] here = new int[2], origin = new int[2];
            getLocationInWindow(here);
            Host.surface.getLocationInWindow(origin);
            Host.nativeEvent(
                    Host.EV_ACTION, slot,
                    (here[0] - origin[0] + getWidth() / 2f) / Host.density,
                    (here[1] - origin[1] + getHeight() / 2f) / Host.density, 1, 0, 0, 0);
        }

        @Override
        public boolean onKeyDown(int code, KeyEvent e) {
            if (area && code == KeyEvent.KEYCODE_ENTER && e.isCtrlPressed() && slot > 0) {
                submit();
                return true;
            }
            return super.onKeyDown(code, e);
        }

        @Override
        public boolean onKeyUp(int code, KeyEvent e) {
            // Pressing Return may have moved the focus here. Releasing it must
            // not move it on again, as it does by default.
            return !area && code == KeyEvent.KEYCODE_ENTER || super.onKeyUp(code, e);
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        protected void onFocusChanged(boolean on, int direction, Rect from) {
            super.onFocusChanged(on, direction, from);
            if (slot > 0) {
                Host.nativeEvent(Host.EV_FOCUS, slot, on ? 1 : 0, 0, 0, 0, 0, 0);
            }
            if (themed) {
                setBackground(background());
            }
        }

        @Override
        @SuppressLint("ClickableViewAccessibility")
        public boolean onTouchEvent(MotionEvent e) {
            // An area scrolls its own text before what it is in scrolls.
            if (area && hasFocus() && (canScrollVertically(1) || canScrollVertically(-1))) {
                getParent().requestDisallowInterceptTouchEvent(true);
            }
            return super.onTouchEvent(e);
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                if (((Place) getLayoutParams()).read(ops)) {
                    mask |= RADIUS << 16; // a pill's corners depend on its size
                }
                place(this);
            }
            String text = (mask & TEXT) != 0 ? Host.readText(ops) : null;
            if ((mask & FONT) != 0) {
                font = Host.readFont(ops);
            }
            if ((mask & INK) != 0) {
                ink = ops.getInt();
            }
            if ((mask & FILL) != 0) {
                fill = ops.getInt();
                hover = ops.getInt();
                press = ops.getInt();
                line = ops.getInt();
            }
            if ((mask & RADIUS) != 0) {
                radius = ops.getInt();
            }
            if ((mask & STATE) != 0) {
                state = ops.getInt();
            }
            if ((mask & PAD) != 0) {
                pad = ops.getInt();
            }
            if ((mask & HINT) != 0) {
                setHint(Host.readText(ops));
            }
            if ((mask & TRAITS) != 0) {
                traits = ops.getInt();
                applyTraits();
            }
            if ((mask & ACCENT) != 0) {
                caret = ops.getInt();
                selection = ops.getInt();
            }
            if ((mask & ~(FRAME | TEXT)) != 0) {
                restyle(mask);
            }
            if (text != null) {
                show(text); // last: traits and style affect what is kept of it
            }
            if ((mask & STATE) != 0) {
                // Only when Go says so: it is not told again what it did not change.
                boolean want = (state & Host.FOCUSED) != 0;
                if (want && !hasFocus()) {
                    Host.focusOn = this;
                } else if (!want && hasFocus()) {
                    Host.focusOff = this;
                }
            }
        }

        /** Replaces the text, leaving the caret where it was. */
        private void show(String s) {
            String was = getText().toString();
            if (was.equals(s)) {
                return;
            }
            int from = getSelectionStart(), to = getSelectionEnd();
            showing = true;
            if ((traits & READ_ONLY) != 0) {
                setText(s);
            } else {
                // Only the part that differs, so as not to disturb an input
                // method that is in the middle of a word elsewhere.
                int max = Math.min(was.length(), s.length()), a = 0, b = 0;
                while (a < max && was.charAt(a) == s.charAt(a)) {
                    a++;
                }
                while (b < max - a && was.charAt(was.length() - 1 - b) == s.charAt(s.length() - 1 - b)) {
                    b++;
                }
                boolean composing = BaseInputConnection.getComposingSpanStart(getText()) >= 0;
                getText().replace(a, was.length() - b, s, a, s.length() - b);
                if (composing && hasFocus()) {
                    Host.inputMethod().restartInput(this); // it holds a word that is no more
                }
            }
            showing = false;
            if (hasFocus() && from >= 0 && to >= 0) {
                int n = getText().length();
                setSelection(Math.min(from, n), Math.min(to, n));
            }
        }

        /** Configures the keyboard. Values index microui.Keyboard and so on. */
        private void applyTraits() {
            boolean secret = (traits & PASSWORD) != 0;
            int type;
            switch (traits & 15) {
                case 3: // number
                    type = InputType.TYPE_CLASS_NUMBER;
                    if (secret) {
                        type |= InputType.TYPE_NUMBER_VARIATION_PASSWORD;
                    }
                    break;
                case 4: // decimal
                    type = InputType.TYPE_CLASS_NUMBER | InputType.TYPE_NUMBER_FLAG_DECIMAL;
                    break;
                case 5: // phone
                    type = InputType.TYPE_CLASS_PHONE;
                    break;
                default:
                    type = InputType.TYPE_CLASS_TEXT;
                    if (secret) {
                        type |= InputType.TYPE_TEXT_VARIATION_PASSWORD;
                        break;
                    }
                    if ((traits & 15) == 1) {
                        type |= InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS;
                    } else if ((traits & 15) == 2) {
                        type |= InputType.TYPE_TEXT_VARIATION_URI;
                    }
                    type |=
                            (traits & NO_CORRECT) != 0
                                    ? InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
                                    : InputType.TYPE_TEXT_FLAG_AUTO_CORRECT;
                    int[] caps = {
                        InputType.TYPE_TEXT_FLAG_CAP_SENTENCES, 0,
                        InputType.TYPE_TEXT_FLAG_CAP_WORDS, InputType.TYPE_TEXT_FLAG_CAP_CHARACTERS,
                    };
                    type |= caps[(traits >> 8) & 3];
            }
            if (area) {
                type |= InputType.TYPE_TEXT_FLAG_MULTI_LINE;
            }
            int[] actions = {
                EditorInfo.IME_ACTION_UNSPECIFIED, EditorInfo.IME_ACTION_DONE, EditorInfo.IME_ACTION_GO,
                EditorInfo.IME_ACTION_NEXT, EditorInfo.IME_ACTION_SEARCH, EditorInfo.IME_ACTION_SEND,
            };
            int action = (traits >> 4) & 15;
            setImeOptions(
                    (action < actions.length ? actions[action] : 0)
                            | EditorInfo.IME_FLAG_NO_EXTRACT_UI
                            | EditorInfo.IME_FLAG_NO_FULLSCREEN);
            showing = true; // some of these set the text again
            setInputType(type);
            setSelectAllOnFocus((traits & SELECT_ON_FOCUS) != 0);
            boolean fixed = (traits & READ_ONLY) != 0;
            setShowSoftInputOnFocus(!fixed);
            if (fixed) {
                setKeyListener(null); // nothing changes it...
                setTextIsSelectable(true); // ...but it can be copied from
            }
            showing = false;
            if (Build.VERSION.SDK_INT >= 26) {
                String[] hints = {
                    null, "username", "password", "newPassword", "smsOTPCode",
                    "emailAddress", "personName", "phoneNumber", "postalAddress",
                };
                int hint = (traits >> 12) & 15;
                if (hint > 0 && hint < hints.length) {
                    setAutofillHints(hints[hint]);
                } else {
                    setAutofillHints((String[]) null);
                }
                setImportantForAutofill(hint > 0 ? IMPORTANT_FOR_AUTOFILL_YES : IMPORTANT_FOR_AUTOFILL_NO);
            }
        }

        private void restyle(int mask) {
            boolean want = (state & Host.PLATFORM_LOOK) == 0;
            boolean all = !styled || want != themed;
            styled = true;
            themed = want;

            setEnabled((state & Host.DISABLED) == 0);
            if (all) {
                if (themed) {
                    setIncludeFontPadding(false);
                    setMinWidth(0);
                    setMinHeight(0);
                    setMinimumWidth(0);
                    setMinimumHeight(0);
                } else {
                    // What an EditText made from scratch would have.
                    EditText e = new EditText(getContext());
                    setBackground(e.getBackground());
                    setPadding(e.getPaddingLeft(), e.getPaddingTop(), e.getPaddingRight(), e.getPaddingBottom());
                    setTextColor(e.getTextColors());
                    setHintTextColor(e.getHintTextColors());
                    setHighlightColor(e.getHighlightColor());
                    setTextSize(TypedValue.COMPLEX_UNIT_PX, e.getTextSize());
                    setTypeface(e.getTypeface());
                    setAlpha(1);
                }
            }
            if (themed) {
                if (all || (mask & (FONT | TRAITS)) != 0) { // an input type brings its own typeface
                    setTypeface(font.paint.getTypeface());
                    setTextSize(TypedValue.COMPLEX_UNIT_PX, font.paint.getTextSize());
                }
                int p = px(pad);
                setPadding(p, area ? p : 0, p, area ? p : 0);
                setTextColor(ink);
                setHintTextColor((ink & 0xffffff) | (ink >>> 24) * 45 / 100 << 24);
                setHighlightColor(selection);
                setAlpha(isEnabled() ? 1 : 0.45f);
                setBackground(background());
                if (all || (mask & ACCENT) != 0) {
                    tint();
                }
            }
            int h = Gravity.START, align = TEXT_ALIGNMENT_TEXT_START; // by the text's own direction
            if ((state & Host.CENTER) != 0) {
                h = Gravity.CENTER_HORIZONTAL;
                align = TEXT_ALIGNMENT_CENTER;
            } else if ((state & Host.RIGHT) != 0) {
                h = Gravity.RIGHT;
                align = TEXT_ALIGNMENT_VIEW_END;
            }
            setTextAlignment(align);
            setGravity(h | (area ? Gravity.TOP : Gravity.CENTER_VERTICAL));
        }

        /** Colors the caret and the selection handles. */
        private void tint() {
            if (Build.VERSION.SDK_INT < 29) {
                return;
            }
            GradientDrawable bar = new GradientDrawable();
            bar.setColor(caret);
            bar.setSize(px(2), 0);
            setTextCursorDrawable(bar);
            Drawable d = getTextSelectHandle();
            if (d != null) {
                d.mutate().setTint(caret);
                setTextSelectHandle(d);
            }
            d = getTextSelectHandleLeft();
            if (d != null) {
                d.mutate().setTint(caret);
                setTextSelectHandleLeft(d);
            }
            d = getTextSelectHandleRight();
            if (d != null) {
                d.mutate().setTint(caret);
                setTextSelectHandleRight(d);
            }
        }

        private Drawable background() {
            Place p = (Place) getLayoutParams();
            GradientDrawable g = new GradientDrawable();
            boolean on = hasFocus();
            g.setColor(on ? press : fill);
            g.setCornerRadius(Math.min(px(radius), Math.min(p.width, p.height) / 2f));
            if (on) {
                g.setStroke(px(2) * 3 / 4, caret);
            } else if (line >>> 24 != 0) {
                g.setStroke(px(1), line);
            }
            return g;
        }
    }

    /** A slider. */
    static final class Slider extends SeekBar implements Node {
        private static final int STEPS = 10000;
        private int slot;

        Slider(Context c) {
            super(c);
            setMax(STEPS);
            setOnSeekBarChangeListener(
                    new OnSeekBarChangeListener() {
                        @Override
                        public void onProgressChanged(SeekBar b, int at, boolean user) {
                            if (user && slot > 0) {
                                Host.nativeEvent(Host.EV_SLIDE, slot, at / (float) STEPS, 0, 0, 0, 0, 0);
                            }
                        }

                        @Override
                        public void onStartTrackingTouch(SeekBar b) {}

                        @Override
                        public void onStopTrackingTouch(SeekBar b) {}
                    });
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & FILL) != 0) {
                ops.getInt();
                ops.getInt();
                setProgressBackgroundTintList(ColorStateList.valueOf(ops.getInt()));
                ops.getInt();
            }
            if ((mask & STATE) != 0) {
                setEnabled((ops.getInt() & Host.DISABLED) == 0);
            }
            if ((mask & ACCENT) != 0) {
                ColorStateList accent = ColorStateList.valueOf(ops.getInt());
                ops.getInt();
                setProgressTintList(accent);
                setThumbTintList(accent);
            }
            if ((mask & VALUE) != 0) {
                setProgress(Math.round(ops.getFloat() * STEPS));
            }
        }
    }

    /** A date, which opens a picker. */
    static final class DateField extends Button implements Node {
        private int slot, ink, fill, radius, state, pad;
        private Host.Font font;
        private String date = "";

        DateField(Context c) {
            super(c);
            setAllCaps(false);
            setMinWidth(0);
            setMinimumWidth(0);
            setStateListAnimator(null);
            setGravity(Gravity.START | Gravity.CENTER_VERTICAL);
            setOnClickListener(v -> pick());
        }

        private void pick() {
            if (slot <= 0) {
                return;
            }
            int[] d = {2000, 1, 1};
            String[] parts = date.split("-");
            for (int i = 0; i < 3 && i < parts.length; i++) {
                d[i] = Integer.parseInt(parts[i]);
            }
            new DatePickerDialog(
                            getContext(),
                            (p, y, m, day) -> {
                                if (slot > 0) {
                                    Host.nativeEdit(slot, String.format(Locale.ROOT, "%04d-%02d-%02d", y, m + 1, day));
                                }
                            },
                            d[0], d[1] - 1, d[2])
                    .show();
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & TEXT) != 0) {
                date = Host.readText(ops);
                setText(date);
            }
            if ((mask & FONT) != 0) {
                font = Host.readFont(ops);
                setTypeface(font.paint.getTypeface());
                setTextSize(TypedValue.COMPLEX_UNIT_PX, font.paint.getTextSize());
            }
            if ((mask & INK) != 0) {
                ink = ops.getInt();
                setTextColor(ink);
            }
            if ((mask & FILL) != 0) {
                fill = ops.getInt();
                ops.getInt();
                ops.getInt();
                ops.getInt();
            }
            if ((mask & RADIUS) != 0) {
                radius = ops.getInt();
            }
            if ((mask & STATE) != 0) {
                state = ops.getInt();
                setEnabled((state & Host.DISABLED) == 0);
            }
            if ((mask & PAD) != 0) {
                pad = ops.getInt();
                setPadding(px(pad), 0, px(pad), 0);
            }
            if ((mask & ACCENT) != 0) {
                ops.getInt();
                ops.getInt();
            }
            if ((mask & (FILL | RADIUS)) != 0) {
                GradientDrawable g = new GradientDrawable();
                g.setColor(fill);
                g.setCornerRadius(px(radius));
                setBackground(new RippleDrawable(ColorStateList.valueOf(0x22ffffff), g, null));
                setPadding(px(pad), 0, px(pad), 0);
            }
        }
    }

    /** An image. */
    static class Picture extends ImageView implements Node {
        private String url = "";
        private int radius;

        Picture(Context c) {
            super(c);
            setClipToOutline(true);
            setOutlineProvider(
                    new ViewOutlineProvider() {
                        @Override
                        public void getOutline(View v, Outline o) {
                            o.setRoundRect(0, 0, v.getWidth(), v.getHeight(), radius);
                        }
                    });
        }

        @Override
        public void setSlot(int s) {}

        void fit(ScaleType how) {
            setScaleType(how);
        }

        /** How many times closer than its size one can look at it, for how large to load it. */
        int closest() {
            return 1;
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            if ((mask & FRAME) != 0) {
                ((Place) getLayoutParams()).read(ops);
                place(this);
            }
            if ((mask & RADIUS) != 0) {
                radius = px(ops.getInt());
                invalidateOutline();
            }
            if ((mask & HINT) != 0) {
                String label = Host.readText(ops);
                setContentDescription(label);
                setImportantForAccessibility(
                        label.isEmpty() ? IMPORTANT_FOR_ACCESSIBILITY_NO : IMPORTANT_FOR_ACCESSIBILITY_YES);
            }
            if ((mask & IMAGE) != 0) {
                int id = ops.getInt(), fit = ops.getInt();
                String from = Host.readText(ops);
                url = from;
                fit(fit == 0 ? ScaleType.CENTER_CROP : fit == 1 ? ScaleType.FIT_CENTER : ScaleType.FIT_XY);
                setImageBitmap(from.isEmpty() ? Host.image(id) : null);
                if (!from.isEmpty()) {
                    Host.load(
                            from, getLayoutParams().width * closest(),
                            (b, late) -> {
                                if (!url.equals(from)) {
                                    return; // showing another by now
                                }
                                setImageBitmap(b);
                                if (late) {
                                    setAlpha(0f); // a whole 0 would be the picture's, not the view's
                                    animate().alpha(1).setDuration(200);
                                }
                            });
                }
            }
        }
    }

    /** An image to look at closer. Nothing of that involves Go. */
    static final class Zoom extends Picture {
        private int slot;
        private float whole = 1; // the scale at which all of it can be seen
        private float zoom = 1; // relative to that
        private float left, top; // where its corner is
        private float width, height; // of the image, in its own pixels
        private final Matrix matrix = new Matrix();
        private final ScaleGestureDetector pinch;
        private final GestureDetector touch;
        private final OverScroller fling;
        private ValueAnimator zooming;

        Zoom(Context c) {
            super(c);
            setScaleType(ScaleType.MATRIX);
            setClickable(true);
            fling = new OverScroller(c);
            pinch =
                    new ScaleGestureDetector(
                            c,
                            new ScaleGestureDetector.SimpleOnScaleGestureListener() {
                                @Override
                                public boolean onScale(ScaleGestureDetector d) {
                                    zoomTo(zoom * d.getScaleFactor(), d.getFocusX(), d.getFocusY());
                                    return true;
                                }

                                // Almost whole is whole: it could not be told, yet takes drags.
                                @Override
                                public void onScaleEnd(ScaleGestureDetector d) {
                                    if (zoom > 1 && zoom < 1.1f) {
                                        glide(1, getWidth() / 2f, getHeight() / 2f);
                                    }
                                }
                            });
            pinch.setQuickScaleEnabled(false); // a second tap is enough
            touch =
                    new GestureDetector(
                            c,
                            new GestureDetector.SimpleOnGestureListener() {
                                @Override
                                public boolean onSingleTapConfirmed(MotionEvent e) {
                                    act(e.getX(), e.getY());
                                    return true;
                                }

                                @Override
                                public boolean onDoubleTap(MotionEvent e) {
                                    glide(zoomed() ? 1 : 2.5f, e.getX(), e.getY());
                                    return true;
                                }

                                @Override
                                public boolean onScroll(MotionEvent a, MotionEvent b, float dx, float dy) {
                                    left -= dx;
                                    top -= dy;
                                    show();
                                    return true;
                                }

                                @Override
                                public boolean onFling(MotionEvent a, MotionEvent b, float vx, float vy) {
                                    float w = getWidth() - width * whole * zoom, h = getHeight() - height * whole * zoom;
                                    fling.fling(
                                            (int) left, (int) top, (int) vx, (int) vy, (int) Math.min(w, left),
                                            (int) Math.max(0, left), (int) Math.min(h, top), (int) Math.max(0, top));
                                    postInvalidateOnAnimation();
                                    return true;
                                }
                            });
            touch.setIsLongpressEnabled(false);
        }

        @Override
        public void setSlot(int s) {
            slot = s;
        }

        @Override
        void fit(ScaleType how) {} // it is shown whole

        @Override
        int closest() {
            return 3;
        }

        boolean zoomed() {
            return zoom > 1.01f;
        }

        @Override
        public void setImageBitmap(Bitmap b) {
            super.setImageBitmap(b);
            width = b == null ? 0 : b.getWidth();
            height = b == null ? 0 : b.getHeight();
            reset();
        }

        @Override
        protected void onSizeChanged(int w, int h, int oldW, int oldH) {
            super.onSizeChanged(w, h, oldW, oldH);
            reset();
        }

        /** Shows all of it. */
        private void reset() {
            if (fling == null) {
                return; // still being made
            }
            still();
            zoom = 1;
            whole = width > 0 && height > 0 ? Math.min(getWidth() / width, getHeight() / height) : 1;
            show();
        }

        /** Stops what it is doing by itself. */
        private void still() {
            fling.forceFinished(true);
            if (zooming != null) {
                zooming.cancel();
                zooming = null;
            }
        }

        /** Keeps the image in the view: in the middle where there is room to spare. */
        private static float within(float at, float size, float room) {
            return size <= room ? (room - size) / 2 : Math.min(Math.max(at, room - size), 0);
        }

        private void show() {
            float k = whole * zoom;
            left = within(left, width * k, getWidth());
            top = within(top, height * k, getHeight());
            matrix.setScale(k, k);
            matrix.postTranslate(left, top);
            setImageMatrix(matrix);
        }

        /** Zooms to z, keeping what is at (x, y) there. */
        private void zoomTo(float z, float x, float y) {
            // Far enough for each of its pixels to be seen.
            z = Math.min(Math.max(z, 1), Math.max(4, 2 / whole));
            float by = z / zoom;
            left = x - (x - left) * by;
            top = y - (y - top) * by;
            zoom = z;
            show();
        }

        private void glide(float z, float x, float y) {
            still();
            zooming = ValueAnimator.ofFloat(zoom, z).setDuration(250);
            zooming.setInterpolator(new PathInterpolator(0.2f, 0.8f, 0.2f, 1));
            zooming.addUpdateListener(a -> zoomTo((float) a.getAnimatedValue(), x, y));
            zooming.start();
        }

        @Override
        public void computeScroll() {
            if (fling.computeScrollOffset()) {
                left = fling.getCurrX();
                top = fling.getCurrY();
                show();
                postInvalidateOnAnimation();
            }
        }

        @Override
        protected void onDetachedFromWindow() {
            super.onDetachedFromWindow();
            still();
        }

        private void act(float x, float y) {
            if (slot <= 0) {
                return;
            }
            int[] here = new int[2], origin = new int[2];
            getLocationInWindow(here);
            Host.surface.getLocationInWindow(origin);
            Host.nativeEvent(
                    Host.EV_ACTION, slot, (here[0] - origin[0] + x) / Host.density,
                    (here[1] - origin[1] + y) / Host.density, 1, 0, 0, 0);
        }

        @Override
        public boolean performClick() {
            act(getWidth() / 2f, getHeight() / 2f);
            return true;
        }

        @Override
        @SuppressLint("ClickableViewAccessibility")
        public boolean onTouchEvent(MotionEvent e) {
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    still();
                    if (zoomed()) {
                        getParent().requestDisallowInterceptTouchEvent(true);
                    }
                    break;
                case MotionEvent.ACTION_POINTER_DOWN:
                    getParent().requestDisallowInterceptTouchEvent(true);
                    break;
            }
            pinch.onTouchEvent(e);
            touch.onTouchEvent(e);
            return true;
        }

        /** The wheel zooms with Ctrl held, as pinching a trackpad does. */
        @Override
        public boolean onGenericMotionEvent(MotionEvent e) {
            if (e.getActionMasked() != MotionEvent.ACTION_SCROLL || (e.getMetaState() & KeyEvent.META_CTRL_ON) == 0) {
                return super.onGenericMotionEvent(e);
            }
            still();
            zoomTo(zoom * (float) Math.pow(1.2, e.getAxisValue(MotionEvent.AXIS_VSCROLL)), e.getX(), e.getY());
            return true;
        }
    }

    /** A view with an appearance, gestures and animations. */
    static final class Pane extends Group {
        private int fill, line, radius, state, role, shadow;
        private String label = "";
        private float alpha = 1, scale = 1, turn;
        private int x, y; // offset, in pixels
        private int enter, leave, curve, ms;
        private boolean change, fresh = true;

        Pane(Context c) {
            super(c);
        }

        private static final float[][] CURVES = {
            {0.2f, 0.8f, 0.2f, 1}, {0.45f, 0, 0.55f, 1}, {0, 0, 1, 1}, {0.34f, 1.4f, 0.64f, 1},
        };

        private ViewPropertyAnimator animation() {
            float[] c = CURVES[curve & 3];
            return animate().setDuration(ms).setInterpolator(new PathInterpolator(c[0], c[1], c[2], c[3]));
        }

        /** Moves to how Go last said to look, or jumps there. */
        private void pose(boolean animated) {
            if (animated) {
                animation().alpha(alpha).scaleX(scale).scaleY(scale).rotation(turn).translationX(x).translationY(y);
                return;
            }
            animate().cancel();
            setAlpha(alpha);
            setScaleX(scale);
            setScaleY(scale);
            setRotation(turn);
            setTranslationX(x);
            setTranslationY(y);
        }

        private static final int FADE = 1, ZOOM = 2, LEFT = 4, RIGHT_EDGE = 8, TOP = 16, BOTTOM = 32, NEAR = 64;

        /** Returns where an effect puts the view, relative to where it belongs. */
        private float awayX(int effect) {
            float d = (effect & NEAR) != 0 ? px(24) : ((Place) getLayoutParams()).width;
            return (effect & LEFT) != 0 ? -d : (effect & RIGHT_EDGE) != 0 ? d : 0;
        }

        private float awayY(int effect) {
            float d = (effect & NEAR) != 0 ? px(24) : ((Place) getLayoutParams()).height;
            return (effect & TOP) != 0 ? -d : (effect & BOTTOM) != 0 ? d : 0;
        }

        /** Plays the enter animation, if there is one. */
        void arrive() {
            fresh = false;
            if (enter == 0) {
                return;
            }
            if ((enter & FADE) != 0) {
                setAlpha(0);
            }
            if ((enter & ZOOM) != 0) {
                setScaleX(scale * 0.92f);
                setScaleY(scale * 0.92f);
            }
            setTranslationX(x + awayX(enter));
            setTranslationY(y + awayY(enter));
            pose(true);
        }

        @Override
        void exit(int lingering) {
            super.exit(lingering);
            if (leave == 0) {
                return;
            }
            ViewPropertyAnimator a = animation();
            if ((leave & FADE) != 0) {
                a.alpha(0);
            }
            if ((leave & ZOOM) != 0) {
                a.scaleX(scale * 0.92f).scaleY(scale * 0.92f);
            }
            if ((leave & (LEFT | RIGHT_EDGE | TOP | BOTTOM)) != 0) {
                a.translationX(x + awayX(leave)).translationY(y + awayY(leave));
            }
        }

        @Override
        public void props(int mask, ByteBuffer ops) {
            boolean shape = false, posed = false;
            int oldFill = fill;
            float movedX = 0, movedY = 0;
            if ((mask & FRAME) != 0) {
                Place p = (Place) getLayoutParams();
                int l = p.left, t = p.top;
                shape = p.read(ops);
                movedX = l - p.left;
                movedY = t - p.top;
                place(this);
            }
            if ((mask & FILL) != 0) {
                fill = ops.getInt();
                ops.getInt(); // how it looks hovered
                ops.getInt(); // and pressed, which is its own affair
                line = ops.getInt();
                shape = true;
            }
            if ((mask & RADIUS) != 0) {
                radius = ops.getInt();
                shape = true;
            }
            if ((mask & STATE) != 0) {
                state = ops.getInt();
                setInert((state & Host.INERT) != 0);
                setClipToOutline((state & Host.CLIPPED) != 0);
                touchable();
                shape = true;
            }
            if ((mask & HINT) != 0) {
                label = Host.readText(ops);
            }
            if ((mask & TRAITS) != 0) {
                role = ops.getInt();
            }
            if ((mask & SHADOW) != 0) {
                shadow = ops.getInt();
                setElevation(px(shadow) / 2f);
            }
            if ((mask & POSE) != 0) {
                alpha = ops.getFloat();
                scale = ops.getFloat();
                turn = ops.getFloat();
                x = px(ops.getInt());
                y = px(ops.getInt());
                posed = true;
            }
            if ((mask & MOTION) != 0) {
                int w = ops.getInt();
                enter = w & 255;
                leave = (w >> 8) & 255;
                curve = (w >> 16) & 255;
                change = w >>> 24 != 0;
                ms = ops.getInt();
            }
            if ((mask & TOUCH) != 0) {
                revealRight = px(ops.getInt());
                revealLeft = px(ops.getInt());
                handle = px(ops.getInt());
            }
            if ((mask & (HINT | TRAITS | STATE)) != 0) {
                describe();
            }
            boolean animated = change && !fresh;
            if (shape) {
                setBackground(background(fill));
                if (animated && oldFill != fill) {
                    ValueAnimator a = ValueAnimator.ofArgb(oldFill, fill).setDuration(ms);
                    GradientDrawable g = (GradientDrawable) getBackground();
                    a.addUpdateListener(v -> g.setColor((int) v.getAnimatedValue()));
                    a.start();
                }
            }
            if (lifted == this) {
                follow();
                return;
            }
            if (animated && (movedX != 0 || movedY != 0)) {
                // It is laid out where it belongs, and moves there from where it was.
                setTranslationX(getTranslationX() + movedX);
                setTranslationY(getTranslationY() + movedY);
                posed = true;
            }
            if (posed && !dragging) {
                pose(animated);
            }
        }

        private GradientDrawable background(int color) {
            Place p = (Place) getLayoutParams();
            GradientDrawable g = new GradientDrawable();
            g.setColor(color);
            g.setCornerRadius(Math.min(px(radius), Math.min(p.width, p.height) / 2f));
            if (line >>> 24 != 0) {
                g.setStroke(px(1), line);
            }
            return g;
        }

        private void describe() {
            boolean on = (state & Host.SELECTED) != 0;
            setContentDescription(label.isEmpty() ? null : label);
            setSelected(on);
            if (Build.VERSION.SDK_INT >= 28) {
                setAccessibilityHeading(role == 5);
            }
            setAccessibilityDelegate(
                    new AccessibilityDelegate() {
                        @Override
                        public void onInitializeAccessibilityNodeInfo(View v, AccessibilityNodeInfo info) {
                            super.onInitializeAccessibilityNodeInfo(v, info);
                            String[] names = {
                                null, "Button", "CheckBox", "Switch", "TabWidget", null, "ImageView", null,
                            };
                            String name = names[role < names.length ? role : 0];
                            if (name != null) {
                                info.setClassName("android.widget." + name);
                            } else if ((state & Host.PRESSABLE) != 0) {
                                info.setClassName("android.widget.Button");
                            }
                            if (role == 2 || role == 3) {
                                info.setCheckable(true);
                                info.setChecked(on);
                            }
                        }
                    });
        }

        // ---- presses

        private float touchX, touchY;

        private void touchable() {
            boolean press = (state & Host.PRESSABLE) != 0, hold = (state & Host.LONG_PRESS) != 0;
            setOnClickListener(press ? v -> act() : null);
            setClickable(press);
            setOnLongClickListener(
                    hold
                            ? v -> {
                                if (slot > 0) {
                                    Host.nativeEvent(Host.EV_GESTURE, slot, 1, 0, 0, 0, 0, 0);
                                }
                                return true;
                            }
                            : null);
            setLongClickable(hold);
            setFocusable(press);
        }

        private void act() {
            if (slot <= 0) {
                return;
            }
            int[] here = new int[2], origin = new int[2];
            getLocationInWindow(here);
            Host.surface.getLocationInWindow(origin);
            Host.nativeEvent(
                    Host.EV_ACTION, slot, (here[0] - origin[0] + touchX) / Host.density,
                    (here[1] - origin[1] + touchY) / Host.density, 1, 0, 0, 0);
        }

        @Override
        protected void drawableStateChanged() {
            super.drawableStateChanged();
            if ((state & Host.PRESSABLE) != 0 && !dragging) {
                setAlpha(isPressed() ? alpha * 0.7f : alpha);
            }
        }

        // ---- swipes

        private float startX, startY;
        private long startTime;
        private boolean watching, dragging;
        private int dir;

        private int swipe() {
            return state >>> Host.SWIPE_SHIFT;
        }

        @Override
        public void requestDisallowInterceptTouchEvent(boolean disallow) {
            if (swipe() == 0 && !draggable()) {
                super.requestDisallowInterceptTouchEvent(disallow);
            } else if (getParent() != null) {
                // This view decides for itself; what it is in should not.
                getParent().requestDisallowInterceptTouchEvent(disallow);
            }
        }

        @Override
        public boolean onInterceptTouchEvent(MotionEvent e) {
            return handles() && follow(e);
        }

        @Override
        @SuppressLint("ClickableViewAccessibility")
        public boolean onTouchEvent(MotionEvent e) {
            if (e.getActionMasked() == MotionEvent.ACTION_DOWN) {
                touchX = e.getX();
                touchY = e.getY();
            }
            if (!handles()) {
                return super.onTouchEvent(e);
            }
            boolean was = dragging || lifted == this;
            if (!follow(e)) {
                return super.onTouchEvent(e);
            }
            if (!was) { // it is no press after all
                MotionEvent cancel = MotionEvent.obtain(e);
                cancel.setAction(MotionEvent.ACTION_CANCEL);
                super.onTouchEvent(cancel);
                cancel.recycle();
            }
            return true;
        }

        private boolean draggable() {
            return (state & Host.DRAGGABLE) != 0;
        }

        @Override
        boolean handles() {
            return swipe() != 0 || draggable() || x != 0 && reveals();
        }

        // ---- being dragged about

        private int revealRight, revealLeft, handle;
        private float fingerX, fingerY; // on the screen
        private float grabX, grabY; // where in the view the finger is that drags it
        private final Runnable liftSoon = this::lift;

        /** Puts the view where the finger is. */
        void follow() {
            if (getParent() == null) {
                return;
            }
            int[] at = new int[2];
            ((View) getParent()).getLocationOnScreen(at);
            Place p = (Place) getLayoutParams();
            animate().cancel();
            setTranslationX(fingerX - at[0] - grabX - p.left);
            setTranslationY(fingerY - at[1] - grabY - p.top);
            setScaleX(scale * 1.03f);
            setScaleY(scale * 1.03f);
        }

        /** Has the view, and what it is in up to what scrolls, on top. */
        private void raise(boolean on) {
            for (View v = this; v instanceof Group && !(v instanceof Content) && v != Host.surface; v = (View) v.getParent()) {
                v.setTranslationZ(on ? px(16) : 0);
            }
        }

        private void report(int phase) {
            if (slot <= 0) {
                return;
            }
            int[] origin = new int[2];
            Host.surface.getLocationOnScreen(origin);
            Host.nativeEvent(
                    Host.EV_DRAG, slot, (fingerX - origin[0]) / Host.density,
                    (fingerY - origin[1]) / Host.density, phase, 0, 0, 0);
        }

        private void lift() {
            if (slot <= 0 || lifted != null || getParent() == null) {
                return;
            }
            int[] at = new int[2];
            ((View) getParent()).getLocationOnScreen(at);
            Place p = (Place) getLayoutParams();
            grabX = fingerX - at[0] - p.left;
            grabY = fingerY - at[1] - p.top;
            lifted = this;
            setPressed(false);
            performHapticFeedback(HapticFeedbackConstants.LONG_PRESS);
            getParent().requestDisallowInterceptTouchEvent(true);
            raise(true);
            follow();
            report(1);
        }

        private void drop(int phase) {
            lifted = null;
            report(phase);
            if (slot <= 0) {
                return; // gone as a result
            }
            // It may belong elsewhere by now: from where the finger left it, there it goes.
            animate().setDuration(220).translationX(x).translationY(y).scaleX(scale).scaleY(scale);
            postDelayed(
                    () -> {
                        if (lifted != this) {
                            raise(false);
                        }
                    },
                    230);
        }

        // ---- revealing what is behind it

        private int side; // which of its sides it is being swiped to: -1 is left
        private boolean armed; // letting go now does something

        private boolean reveals() {
            return revealLeft > 0 || revealRight > 0;
        }

        private void pull(int what) {
            if (slot > 0) {
                Host.nativeEvent(Host.EV_PULL, slot, what, 0, 0, 0, 0, 0);
            }
        }

        private float pulledFrom; // its offset when the swipe began

        private float pulledTo(float dx) {
            float p = pulledFrom + dx, w = getWidth();
            return side < 0 ? Math.min(Math.max(p, -w), 0) : Math.max(Math.min(p, w), 0);
        }

        private void pulled(float dx) {
            float p = pulledTo(dx);
            setTranslationX(p);
            boolean far = Math.abs(p) > getWidth() * 0.55f;
            if (far != armed) {
                armed = far;
                performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK);
                pull(far ? 3 : 4);
            }
        }

        private void letGo(float dx, float speed, boolean ended) {
            if (slot <= 0) {
                return;
            }
            float p = Math.abs(pulledTo(dx));
            int reach = side < 0 ? revealLeft : revealRight;
            speed *= side;
            float fling = px(1) * 0.4f;
            if (ended && armed && speed > -fling) {
                Host.nativeEvent(Host.EV_GESTURE, slot, (side < 0 ? 1 : 2) << 1, 0, 0, 0, 0, 0);
            } else {
                pull(ended && (speed > fling || speed > -fling && p > reach / 2f) ? 5 : 6);
            }
            if (slot > 0) {
                animate().setDuration(220).translationX(x).translationY(y);
            }
        }

        /** Handles a touch, reporting whether it is part of a drag. */
        private boolean follow(MotionEvent e) {
            fingerX = e.getRawX();
            fingerY = e.getRawY();
            if (lifted == this) {
                switch (e.getActionMasked()) {
                    case MotionEvent.ACTION_MOVE:
                        follow();
                        report(2);
                        break;
                    case MotionEvent.ACTION_UP:
                        drop(3);
                        break;
                    case MotionEvent.ACTION_CANCEL:
                        drop(4);
                        break;
                }
                return true;
            }
            if (draggable()) {
                switch (e.getActionMasked()) {
                    case MotionEvent.ACTION_DOWN:
                        startX = fingerX;
                        startY = fingerY;
                        removeCallbacks(liftSoon);
                        if (handle > 0 && e.getX() > getWidth() - handle) {
                            lift();
                            return true;
                        }
                        postDelayed(liftSoon, 350);
                        break;
                    case MotionEvent.ACTION_MOVE:
                        float moved = Math.max(Math.abs(fingerX - startX), Math.abs(fingerY - startY));
                        if (moved > ViewConfiguration.get(getContext()).getScaledTouchSlop()) {
                            removeCallbacks(liftSoon);
                        }
                        break;
                    default:
                        removeCallbacks(liftSoon);
                }
                if (swipe() == 0) {
                    return false;
                }
            }
            float dx = e.getRawX() - startX, dy = e.getRawY() - startY;
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    startX = e.getRawX();
                    startY = e.getRawY();
                    startTime = e.getEventTime();
                    watching = true;
                    dragging = false;
                    return false;
                case MotionEvent.ACTION_MOVE:
                    if (!dragging && e.getPointerCount() > 1) {
                        watching = false; // two fingers pinch what is in it
                    }
                    if (!watching) {
                        return false;
                    }
                    if (!dragging) {
                        if (Math.max(Math.abs(dx), Math.abs(dy)) < ViewConfiguration.get(getContext()).getScaledTouchSlop()) {
                            return false;
                        }
                        dir = Math.abs(dx) > Math.abs(dy) ? (dx > 0 ? 2 : 1) : (dy > 0 ? 8 : 4);
                        int can = swipe();
                        if (reveals()) { // one that is aside can also be swiped back
                            can |= x < 0 ? 2 : x > 0 ? 1 : 0;
                        }
                        if ((can & dir) == 0 || !atEdge() || scrolls(this, dir)) {
                            watching = false;
                            return false;
                        }
                        dragging = true;
                        if (getParent() != null) {
                            getParent().requestDisallowInterceptTouchEvent(true);
                        }
                        animate().cancel();
                        setAlpha(alpha);
                        if (reveals()) {
                            armed = false;
                            pulledFrom = x;
                            side = x < 0 || x == 0 && dir == 1 ? -1 : 1;
                            if (x == 0) {
                                pull(side < 0 ? 1 : 2);
                            }
                        }
                    }
                    if (reveals()) {
                        pulled(dx);
                        return true;
                    }
                    if ((dir & 3) != 0) {
                        setTranslationX(x + along(dx));
                    } else {
                        setTranslationY(y + along(dy));
                    }
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    watching = false;
                    if (!dragging) {
                        return false;
                    }
                    if (reveals()) {
                        dragging = false;
                        letGo(dx, dx / Math.max(e.getEventTime() - startTime, 1), e.getActionMasked() == MotionEvent.ACTION_UP);
                        return true;
                    }
                    float far = Math.abs(along((dir & 3) != 0 ? dx : dy));
                    float size = (dir & 3) != 0 ? getWidth() : getHeight();
                    float speed = far / Math.max(e.getEventTime() - startTime, 1);
                    dragging = false;
                    if (e.getActionMasked() == MotionEvent.ACTION_UP && slot > 0
                            && (far > Math.min(size * 0.35f, px(160)) || far > px(24) && speed > px(1) * 0.5f)) {
                        Host.nativeEvent(Host.EV_GESTURE, slot, dir << 1, 0, 0, 0, 0, 0);
                    }
                    if (slot > 0) { // not gone as a result: back it goes
                        animate().setDuration(220).translationX(x).translationY(y);
                    }
                    return true;
                default:
                    return dragging;
            }
        }

        /** Returns how far a drag by d goes in its direction. */
        private float along(float d) {
            return (dir & (2 | 8)) != 0 ? Math.max(d, 0) : Math.min(d, 0);
        }

        /** Reports whether the drag started where one in its direction may. */
        private boolean atEdge() {
            if ((swipe() & 16) == 0) {
                return true;
            }
            int[] here = new int[2];
            getLocationOnScreen(here);
            float at = (dir & 3) != 0 ? startX - here[0] : startY - here[1];
            float size = (dir & 3) != 0 ? getWidth() : getHeight();
            return ((dir & (2 | 8)) != 0 ? at : size - at) < px(28);
        }

        /** Reports whether something in g, where the touch began, wants to scroll that way. */
        private boolean scrolls(ViewGroup g, int dir) {
            Rect r = new Rect();
            for (int i = g.getChildCount() - 1; i >= 0; i--) {
                View v = g.getChildAt(i);
                boolean zoomed = v instanceof Zoom && ((Zoom) v).zoomed();
                if (!(v instanceof ViewGroup) && !zoomed) {
                    continue;
                }
                int[] at = new int[2];
                v.getLocationOnScreen(at);
                r.set(at[0], at[1], at[0] + v.getWidth(), at[1] + v.getHeight());
                if (!r.contains((int) startX, (int) startY)) {
                    continue;
                }
                if (zoomed || v instanceof ScrollView && (dir == 8 && v.canScrollVertically(-1) || dir == 4 && v.canScrollVertically(1))
                        || v instanceof HorizontalScrollView
                                && (dir == 2 && v.canScrollHorizontally(-1) || dir == 1 && v.canScrollHorizontally(1))
                        || scrolls((ViewGroup) v, dir)) {
                    return true;
                }
            }
            return false;
        }
    }
}
