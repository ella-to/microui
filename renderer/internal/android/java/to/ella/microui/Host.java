package to.ella.microui;

import android.app.Activity;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.res.Configuration;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Rect;
import android.graphics.Typeface;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.util.LruCache;
import android.util.SparseArray;
import android.view.Choreographer;
import android.view.RoundedCorner;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.WindowManager;
import android.view.inputmethod.InputMethodManager;
import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.TimeZone;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The Android side of the native renderer: owns the surface and applies the batches that package
 * scene encodes. See scene.go for the wire format and host.go for the event kinds; the numbers
 * here must match. Runs on the UI thread, except as noted.
 */
final class Host {
    static final int EV_ATTACH = 1, EV_VIEWPORT = 2, EV_ACTION = 3, EV_SCROLL = 4;
    static final int EV_MOVE = 5, EV_DOWN = 6, EV_UP = 7, EV_FOCUS = 10, EV_GESTURE = 11, EV_SLIDE = 14, EV_KEYBOARD = 15, EV_CORNERS = 16, EV_APPEARANCE = 17, EV_DRAG = 18, EV_PULL = 19, EV_DISMISS = 20;

    static final int KIND_SCROLL = 3, KIND_BUTTON = 4;
    static final int KIND_BOX = 5, KIND_TEXT = 6, KIND_ICON = 7;
    static final int KIND_FIELD = 8, KIND_AREA = 9, KIND_VIEW = 10, KIND_IMAGE = 11;
    static final int KIND_SLIDER = 12, KIND_DATE = 13, KIND_ZOOM = 14;

    static final int LOADING = 1, DISABLED = 2, PLATFORM_LOOK = 4, CENTER = 8, RIGHT = 16;
    static final int FOCUSED = 32, INERT = 64, PRESSABLE = 128, LONG_PRESS = 256, CLIPPED = 512;
    static final int SELECTED = 1024, DRAGGABLE = 2048, SWIPE_SHIFT = 16;

    /** A font and its position in a line. Sizes are in pixels. */
    static final class Font {
        Paint paint;
        float ascent; // positive
    }

    private static final Handler main = new Handler(Looper.getMainLooper());
    private static final AtomicBoolean framePending = new AtomicBoolean();
    private static final ArrayList<Font> fonts = new ArrayList<>();

    static Activity activity;
    static Views.Surface surface;
    static float density = 1;

    /** Views by slot. Slot 0 is the surface. */
    private static final ArrayList<View> views = new ArrayList<>();

    private Host() {}

    static native void nativeStart(String timeZone, int secondsEast);

    static native void nativeEvent(
            int kind, int slot, float a, float b, float c, float d, float e, float f);

    static native void nativeEdit(int slot, String text);

    static native void nativeFrame();

    /** Goes back, returning whether there was anything to go back from. */
    static native boolean nativeBack();

    // ---- life cycle -------------------------------------------------------------------------

    static void attach(Activity a) {
        activity = a;
        Window w = a.getWindow();
        w.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS);
        w.setStatusBarColor(Color.TRANSPARENT);
        w.setNavigationBarColor(Color.TRANSPARENT);
        if (Build.VERSION.SDK_INT >= 30) {
            w.setDecorFitsSystemWindows(false);
        } else {
            w.getDecorView()
                    .setSystemUiVisibility(
                            View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        }
        surface = new Views.Surface(a);
        views.clear();
        views.add(surface);
        nativeEvent(EV_ATTACH, 0, 0, 0, 0, 0, 0, 0);
        a.setContentView(
                surface,
                new ViewGroup.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        surface.setOnApplyWindowInsetsListener(
                (v, insets) -> {
                    ((Views.Surface) v).insets = insets;
                    viewport();
                    corners(insets);
                    if (Build.VERSION.SDK_INT >= 30 && !Keyboard.moving) {
                        keyboard(Keyboard.height(insets));
                    }
                    return insets;
                });
        if (Build.VERSION.SDK_INT >= 30) {
            Keyboard.follow(surface);
        }
        appearance();
        TimeZone zone = TimeZone.getDefault();
        nativeStart(zone.getID(), zone.getOffset(System.currentTimeMillis()) / 1000);
        requestFrame();
    }

    static void detach(Activity a) {
        if (activity == a) {
            activity = null;
        }
    }

    /** Reports the surface's size and safe area. */
    static void viewport() {
        if (surface == null || surface.getWidth() == 0) {
            return;
        }
        density = surface.getResources().getDisplayMetrics().density;
        int l = 0, t = 0, r = 0, b = 0;
        WindowInsets in = surface.insets;
        if (in != null && Build.VERSION.SDK_INT >= 30) {
            android.graphics.Insets i =
                    in.getInsets(
                            WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
            l = i.left;
            t = i.top;
            r = i.right;
            b = i.bottom;
        } else if (in != null) {
            l = in.getSystemWindowInsetLeft();
            t = in.getSystemWindowInsetTop();
            r = in.getSystemWindowInsetRight();
            b = in.getSystemWindowInsetBottom();
        }
        nativeEvent(
                EV_VIEWPORT, 0, surface.getWidth() / density, surface.getHeight() / density,
                t / density, r / density, b / density, l / density);
    }

    private static int covered; // at the bottom, by the keyboard, in pixels
    private static boolean reveal;

    /** Reports how much of the bottom of the surface the keyboard covers, in pixels. */
    static void keyboard(int height) {
        if (height == covered) {
            return;
        }
        if (covered == 0) {
            reveal = true; // it is coming up: keep what is typed in clear of it
        }
        covered = height;
        nativeEvent(EV_KEYBOARD, 0, height / density, 0, 0, 0, 0, 0);
    }

    /** Reports the screen's corners. */
    private static void corners(WindowInsets in) {
        if (Build.VERSION.SDK_INT >= 31) {
            RoundedCorner c = in.getRoundedCorner(RoundedCorner.POSITION_TOP_LEFT);
            nativeEvent(EV_CORNERS, 0, c == null ? 0 : c.getRadius() / density, 0, 0, 0, 0, 0);
        }
    }

    /** Scrolls the focused field into view. */
    private static void reveal() {
        View f = surface.findFocus();
        if (f instanceof Views.Field) {
            int margin = Views.px(8);
            f.requestRectangleOnScreen(
                    new Rect(0, -margin, f.getWidth(), f.getHeight() + margin), false);
        }
    }

    /** Safe from any thread. */
    static void stop() {
        main.post(
                () -> {
                    if (activity != null) {
                        activity.finish();
                    }
                });
    }

    // ---- frames -----------------------------------------------------------------------------

    private static final Choreographer.FrameCallback onFrame =
            time -> {
                framePending.set(false);
                if (activity != null) {
                    nativeFrame();
                    if (reveal) {
                        reveal = false;
                        main.post(Host::reveal); // once this frame is laid out
                    }
                }
            };

    /** Safe from any thread. */
    static void requestFrame() {
        if (!framePending.compareAndSet(false, true)) {
            return;
        }
        if (Looper.myLooper() == Looper.getMainLooper()) {
            Choreographer.getInstance().postFrameCallback(onFrame);
        } else {
            main.post(() -> Choreographer.getInstance().postFrameCallback(onFrame));
        }
    }

    // ---- text -------------------------------------------------------------------------------

    /** Fonts registered, by family. */
    private static final HashMap<String, Typeface> faces = new HashMap<>();

    static void registerFont(String family, ByteBuffer data) {
        byte[] b = new byte[data.remaining()];
        data.get(b);
        try {
            File f = File.createTempFile("font", ".ttf", activity.getCacheDir());
            try (FileOutputStream out = new FileOutputStream(f)) {
                out.write(b);
            }
            faces.put(family, Typeface.createFromFile(f));
            f.delete();
        } catch (IOException | RuntimeException e) {
            Log.i("microui", "cannot load font " + family + ": " + e);
        }
    }

    /** Reports what appearance the user has chosen. */
    static void appearance() {
        Configuration c = activity.getResources().getConfiguration();
        boolean dark = (c.uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
        nativeEvent(EV_APPEARANCE, 0, dark ? 1 : 0, c.fontScale, 0, 0, 0, 0);
    }

    static float defineFont(int id, float size, int weight, boolean italic, String family) {
        density = activity.getResources().getDisplayMetrics().density;
        Typeface face = faces.get(family);
        if (face == null) {
            face = family.isEmpty() ? Typeface.DEFAULT : Typeface.create(family, Typeface.NORMAL);
        }
        if (Build.VERSION.SDK_INT >= 28) {
            face = Typeface.create(face, weight, italic);
        } else {
            int style = (weight >= 600 ? Typeface.BOLD : 0) | (italic ? Typeface.ITALIC : 0);
            face = Typeface.create(face, style);
        }
        Font f = new Font();
        f.paint = new Paint(Paint.ANTI_ALIAS_FLAG | Paint.SUBPIXEL_TEXT_FLAG);
        f.paint.setTypeface(face);
        f.paint.setTextSize(size * density);
        Paint.FontMetrics m = f.paint.getFontMetrics();
        f.ascent = -m.ascent;
        while (fonts.size() <= id) {
            fonts.add(f);
        }
        fonts.set(id, f);
        return (m.descent - m.ascent) / density;
    }

    /** An icon, in a 24 by 24 box. */
    static final class IconPath {
        final Path path = new Path();
        boolean solid;
    }

    static final SparseArray<IconPath> icons = new SparseArray<>();

    /** Makes an icon of the commands M x y, L x y, C x y x y x y and Z. */
    static void defineIcon(int id, String path, boolean solid) {
        IconPath icon = new IconPath();
        icon.solid = solid;
        Matcher m = Pattern.compile("([MLCZ])([^MLCZ]*)").matcher(path);
        while (m.find()) {
            String[] s = m.group(2).trim().split("\\s+");
            float[] v = new float[6];
            for (int i = 0; i < s.length && i < 6 && !s[i].isEmpty(); i++) {
                v[i] = Float.parseFloat(s[i]);
            }
            switch (m.group(1).charAt(0)) {
                case 'M':
                    icon.path.moveTo(v[0], v[1]);
                    break;
                case 'L':
                    icon.path.lineTo(v[0], v[1]);
                    break;
                case 'C':
                    icon.path.cubicTo(v[0], v[1], v[2], v[3], v[4], v[5]);
                    break;
                default:
                    icon.path.close();
            }
        }
        icons.put(id, icon);
    }

    /** The files images were made from, by id. */
    private static final SparseArray<byte[]> images = new SparseArray<>();

    static void defineImage(int id, ByteBuffer data) {
        byte[] b = new byte[data.remaining()];
        data.get(b);
        images.put(id, b);
    }

    /**
     * Returns an image made from data. Decoded, one takes many times what its file does, so only
     * the ones used lately are kept that way, along with those on the screen.
     */
    static Bitmap image(int id) {
        Bitmap b = loaded.get("#" + id);
        byte[] data = images.get(id);
        if (b == null && data != null) {
            b = BitmapFactory.decodeByteArray(data, 0, data.length);
            if (b != null) {
                loaded.put("#" + id, b);
            }
        }
        return b;
    }

    /** Images used lately, by address, or by # and their id. */
    private static final LruCache<String, Bitmap> loaded =
            new LruCache<String, Bitmap>((int) Math.min(Runtime.getRuntime().maxMemory() / 8, 64 << 20)) {
                @Override
                protected int sizeOf(String url, Bitmap b) {
                    return b.getByteCount();
                }
            };

    private static final ExecutorService loaders = Executors.newFixedThreadPool(4);

    interface Loaded {
        void show(Bitmap b, boolean late);
    }

    /** Loads an image and shows it, at once if it can; width is roughly how wide it will be. */
    static void load(String url, int width, Loaded then) {
        Bitmap have = loaded.get(url);
        if (have != null) {
            then.show(have, false);
            return;
        }
        loaders.execute(
                () -> {
                    try {
                        HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
                        c.setConnectTimeout(15000);
                        c.setReadTimeout(30000);
                        byte[] data;
                        try (InputStream in = c.getInputStream()) {
                            ByteArrayOutputStream out = new ByteArrayOutputStream();
                            byte[] part = new byte[16384];
                            for (int n; (n = in.read(part)) > 0; ) {
                                out.write(part, 0, n);
                            }
                            data = out.toByteArray();
                        }
                        // Decode it no larger than need be.
                        BitmapFactory.Options o = new BitmapFactory.Options();
                        o.inJustDecodeBounds = true;
                        BitmapFactory.decodeByteArray(data, 0, data.length, o);
                        o.inJustDecodeBounds = false;
                        for (o.inSampleSize = 1; width > 0 && o.outWidth / (o.inSampleSize * 2) >= width; ) {
                            o.inSampleSize *= 2;
                        }
                        Bitmap b = BitmapFactory.decodeByteArray(data, 0, data.length, o);
                        if (b != null) {
                            loaded.put(url, b);
                            main.post(() -> then.show(b, true));
                        }
                    } catch (IOException | RuntimeException e) {
                        Log.i("microui", "cannot load " + url + ": " + e);
                    }
                });
    }

    static void setClipboard(String s) {
        ClipboardManager c = (ClipboardManager) activity.getSystemService(Context.CLIPBOARD_SERVICE);
        c.setPrimaryClip(ClipData.newPlainText("", s));
    }

    static float textWidth(int font, String s) {
        return fonts.get(font).paint.measureText(s) / density;
    }

    // ---- focus ------------------------------------------------------------------------------

    /**
     * The field to focus or leave once a whole batch is applied. Moving from one to another must
     * not pass through neither: the keyboard would go and come back.
     */
    static Views.Field focusOn, focusOff;

    static InputMethodManager inputMethod() {
        return (InputMethodManager) activity.getSystemService(Context.INPUT_METHOD_SERVICE);
    }

    private static void applyFocus() {
        Views.Field on = focusOn, off = focusOff;
        focusOn = focusOff = null;
        if (on != null) {
            on.requestFocus();
            inputMethod().showSoftInput(on, 0);
        } else if (off != null) {
            leaveField();
        }
    }

    /** Reports a tap on nothing in particular, which may put the keyboard away. */
    static void dismiss() {
        if (surface.findFocus() instanceof Views.Field) {
            nativeEvent(EV_DISMISS, 0, 0, 0, 0, 0, 0, 0);
        }
    }

    /** Takes the focus from the field that has it, if any, and puts the keyboard away. */
    static void leaveField() {
        if (surface.findFocus() instanceof Views.Field) {
            surface.requestFocus();
            inputMethod().hideSoftInputFromWindow(surface.getWindowToken(), 0);
        }
    }

    // ---- batches ----------------------------------------------------------------------------

    /** The views a batch made. */
    private static final ArrayList<Views.Pane> arrived = new ArrayList<>();

    static void apply(ByteBuffer ops) {
        ops.order(ByteOrder.LITTLE_ENDIAN);
        while (ops.hasRemaining()) {
            int w = ops.getInt(), slot = w >>> 8;
            switch (w & 255) {
                case 1: { // create
                    int k = ops.getInt();
                    View v = Views.create(activity, k & 255, slot);
                    while (views.size() <= slot) {
                        views.add(null);
                    }
                    views.set(slot, v);
                    body(views.get(k >>> 8)).addView(v);
                    if (v instanceof Views.Pane) {
                        arrived.add((Views.Pane) v);
                    }
                    break;
                }
                case 2: { // remove
                    View v = views.set(slot, null);
                    ((Views.Node) v).setSlot(-1);
                    if (v.hasFocus()) {
                        leaveField();
                    }
                    ((ViewGroup) v.getParent()).removeView(v);
                    break;
                }
                case 6: // forget
                    ((Views.Node) views.set(slot, null)).setSlot(-1);
                    break;
                case 7: { // exit
                    Views.Group v = (Views.Group) views.set(slot, null);
                    int ms = ops.getInt();
                    v.setSlot(-1);
                    if (v.hasFocus()) {
                        leaveField();
                    }
                    v.exit(ms);
                    break;
                }
                case 3: { // move
                    int before = ops.getInt();
                    View v = views.get(slot);
                    ((Views.Group) v.getParent()).move(v, before == 0 ? null : views.get(before));
                    break;
                }
                case 4: // properties
                    ((Views.Node) views.get(slot)).props(ops.getInt(), ops);
                    break;
                case 5:
                    setBackground(ops.getInt());
                    break;
                default:
                    throw new IllegalStateException("microui: bad batch");
            }
        }
        for (Views.Pane v : arrived) {
            v.arrive();
        }
        arrived.clear();
        surface.stack();
        if (Views.lifted != null) {
            Views.lifted.follow(); // what it is in may have scrolled
        }
        applyFocus();
    }

    /** Returns the view that holds v's children. */
    private static ViewGroup body(View v) {
        return v instanceof Views.Scroller ? ((Views.Scroller) v).content : (ViewGroup) v;
    }

    static String readText(ByteBuffer ops) {
        int n = ops.getInt();
        byte[] b = new byte[n];
        ops.get(b);
        ops.position(ops.position() + (-n & 3));
        return new String(b, StandardCharsets.UTF_8);
    }

    static Font readFont(ByteBuffer ops) {
        return fonts.get(ops.getInt());
    }

    private static void setBackground(int c) {
        surface.setBackgroundColor(c);
        // Have the status bar's icons contrast with it.
        boolean light = Color.red(c) * 3 + Color.green(c) * 6 + Color.blue(c) > 1275;
        if (Build.VERSION.SDK_INT >= 30) {
            WindowInsetsController bars = activity.getWindow().getInsetsController();
            int mask =
                    WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                            | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            if (bars != null) {
                bars.setSystemBarsAppearance(light ? mask : 0, mask);
            }
        } else {
            int flags = surface.getSystemUiVisibility() & ~View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            surface.setSystemUiVisibility(light ? flags | View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR : flags);
        }
    }
}
