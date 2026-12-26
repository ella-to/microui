//go:build cgo && desktop && !android

#include "gtk_linux.h"

#include <dlfcn.h>
#include <fontconfig/fontconfig.h>
#include <gtk/gtk.h>
#include <pango/pangocairo.h>
#include <pango/pangofc-fontmap.h>
#include <string.h>

#include "_cgo_export.h"

static GtkWindow *window;
static GtkWidget *view;
static GtkIMContext *im;
static GMainLoop *loop;
static gboolean typing;

// ---- the widget that fills the window ------------------------------------------

// MuiView shows a picture, or has a GtkGLArea fill it.
typedef struct {
  GtkWidget parent;
  GtkWidget *gl;
  GdkTexture *picture;
  int w, h, scale;
  int want_w, want_h; // to begin with
} MuiView;
typedef struct { GtkWidgetClass parent; } MuiViewClass;
G_DEFINE_TYPE(MuiView, mui_view, GTK_TYPE_WIDGET)
#define VIEW ((MuiView *)view)

static void resized(MuiView *v) {
  int w = gtk_widget_get_width(GTK_WIDGET(v)), h = gtk_widget_get_height(GTK_WIDGET(v));
  int s = gtk_widget_get_scale_factor(GTK_WIDGET(v));
  if (w <= 0 || h <= 0 || (w == v->w && h == v->h && s == v->scale)) return;
  v->w = w, v->h = h, v->scale = s;
  goResize(w * s, h * s, s);
}

static void allocate(GtkWidget *w, int width, int height, int baseline) {
  MuiView *v = (MuiView *)w;
  if (v->gl) gtk_widget_size_allocate(v->gl, &(GtkAllocation){0, 0, width, height}, -1);
  resized(v);
}

static void measure(GtkWidget *w, GtkOrientation o, int size, int *min, int *natural, int *a, int *b) {
  MuiView *v = (MuiView *)w;
  if (v->gl) gtk_widget_measure(v->gl, o, size, min, natural, a, b); // or GTK complains
  *min = 0;
  *natural = o == GTK_ORIENTATION_HORIZONTAL ? v->want_w : v->want_h;
  *a = *b = -1;
}

static void snapshot(GtkWidget *w, GtkSnapshot *s) {
  MuiView *v = (MuiView *)w;
  if (v->picture) {
    graphene_rect_t r = GRAPHENE_RECT_INIT(0, 0, gtk_widget_get_width(w), gtk_widget_get_height(w));
    gtk_snapshot_append_texture(s, v->picture, &r);
  } else if (v->gl) {
    gtk_widget_snapshot_child(w, v->gl, s);
  }
}

static void dispose(GObject *o) {
  MuiView *v = (MuiView *)o;
  g_clear_pointer(&v->gl, gtk_widget_unparent);
  g_clear_object(&v->picture);
  G_OBJECT_CLASS(mui_view_parent_class)->dispose(o);
}

static void mui_view_class_init(MuiViewClass *c) {
  GtkWidgetClass *w = GTK_WIDGET_CLASS(c);
  w->size_allocate = allocate;
  w->measure = measure;
  w->snapshot = snapshot;
  G_OBJECT_CLASS(c)->dispose = dispose;
}

static void mui_view_init(MuiView *v) { gtk_widget_set_focusable(GTK_WIDGET(v), TRUE); }

// ---- input ------------------------------------------------------------------------

static int mods(GdkModifierType s) {
  return (s & GDK_SHIFT_MASK ? 1 : 0) | (s & GDK_CONTROL_MASK ? 2 : 0) | (s & GDK_ALT_MASK ? 4 : 0) |
         (s & (GDK_SUPER_MASK | GDK_META_MASK) ? 8 : 0);
}

// where returns the position of an event in the view.
static gboolean where(GdkEvent *e, double *x, double *y) {
  double ex, ey, tx, ty;
  if (!gdk_event_get_position(e, &ex, &ey)) return FALSE;
  gtk_native_get_surface_transform(GTK_NATIVE(window), &tx, &ty);
  graphene_point_t in = GRAPHENE_POINT_INIT(ex - tx, ey - ty), out;
  if (!gtk_widget_compute_point(GTK_WIDGET(window), view, &in, &out)) return FALSE;
  *x = out.x, *y = out.y;
  return TRUE;
}

static gboolean on_event(GtkEventControllerLegacy *c, GdkEvent *e, gpointer data) {
  static double pinch = 1;
  // Fingers are told apart by the address of their sequence.
  static GdkEventSequence *fingers[10];
  double x, y;
  GdkEventType t = gdk_event_get_event_type(e);
  switch (t) {
  case GDK_BUTTON_PRESS:
  case GDK_BUTTON_RELEASE:
  case GDK_MOTION_NOTIFY: {
    if (!where(e, &x, &y)) return FALSE;
    if (gdk_event_get_pointer_emulated(e)) return FALSE; // by a finger
    goMods(mods(gdk_event_get_modifier_state(e)));
    if (t == GDK_MOTION_NOTIFY) {
      goPointer(1, 0, x, y, 0, 0);
      return FALSE;
    }
    static const int buttons[] = {-1, 0, 1, 2, -1, -1, -1, -1, 3};
    guint b = gdk_button_event_get_button(e);
    if (b >= G_N_ELEMENTS(buttons) || buttons[b] < 0) return FALSE;
    if (t == GDK_BUTTON_PRESS) gtk_widget_grab_focus(view);
    goPointer(t == GDK_BUTTON_PRESS ? 0 : 2, 0, x, y, buttons[b], 0);
    return TRUE;
  }
  case GDK_TOUCH_BEGIN:
  case GDK_TOUCH_UPDATE:
  case GDK_TOUCH_END:
  case GDK_TOUCH_CANCEL: {
    if (!where(e, &x, &y)) return FALSE;
    GdkEventSequence *q = gdk_event_get_event_sequence(e);
    int id = -1;
    for (int i = 0; i < 10; i++)
      if (fingers[i] == q) id = i;
    if (id < 0 && t == GDK_TOUCH_BEGIN)
      for (int i = 9; i >= 0; i--)
        if (!fingers[i]) id = i;
    if (id < 0) return FALSE;
    fingers[id] = t == GDK_TOUCH_END || t == GDK_TOUCH_CANCEL ? NULL : q;
    goPointer(t == GDK_TOUCH_BEGIN ? 0 : t == GDK_TOUCH_UPDATE ? 1 : t == GDK_TOUCH_END ? 2 : 3, id + 1, x, y, 0, 1);
    return TRUE;
  }
  case GDK_TOUCHPAD_PINCH:
    switch (gdk_touchpad_event_get_gesture_phase(e)) {
    case GDK_TOUCHPAD_GESTURE_PHASE_BEGIN: pinch = 1; break;
    case GDK_TOUCHPAD_GESTURE_PHASE_UPDATE: {
      double s = gdk_touchpad_event_get_pinch_scale(e);
      if (s > 0) goMagnify(s / pinch), pinch = s;
      break;
    }
    default: break;
    }
    return TRUE;
  default: return FALSE;
  }
}

static void on_leave(GtkEventControllerMotion *c, gpointer data) { goLeave(); }

static gboolean on_scroll(GtkEventControllerScroll *c, double dx, double dy, gpointer data) {
  gboolean fine = gtk_event_controller_scroll_get_unit(c) == GDK_SCROLL_UNIT_SURFACE;
  double k = fine ? 1 : 60; // for each notch of a wheel
  goMods(mods(gtk_event_controller_get_current_event_state(GTK_EVENT_CONTROLLER(c))));
  goWheel(dx * k, dy * k, fine);
  return TRUE;
}

static void on_decelerate(GtkEventControllerScroll *c, double vx, double vy, gpointer data) { goFling(vx, vy); }

// letter returns what a key is on a Latin keyboard, so that Ctrl and the key
// for C copies whatever alphabet it types.
static guint letter(guint val, guint code) {
  guint lower = gdk_keyval_to_lower(val), found = lower;
  if (gdk_keyval_to_unicode(lower) < 128) return lower;
  GdkKeymapKey *keys;
  guint *vals;
  int n;
  if (gdk_display_map_keycode(gtk_widget_get_display(view), code, &keys, &vals, &n)) {
    for (int i = 0; i < n; i++)
      if (keys[i].level == 0 && vals[i] >= 'a' && vals[i] <= 'z') {
        found = vals[i];
        break;
      }
    g_free(keys);
    g_free(vals);
  }
  return found;
}

static gboolean on_key(GtkEventControllerKey *c, guint val, guint code, GdkModifierType state, gpointer data) {
  int m = mods(state);
  GdkEvent *e = gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(c));
  if (typing && gtk_im_context_filter_keypress(im, e)) return TRUE;
  if (goKey(m & 6 ? letter(val, code) : gdk_keyval_to_lower(val), m, 1)) return TRUE;
  gunichar r = gdk_keyval_to_unicode(val);
  if (r >= ' ' && r != 0x7f && !(m & (2 | 8))) {
    char buf[8];
    goText(0, buf, g_unichar_to_utf8(r, buf), 0);
    return TRUE;
  }
  return FALSE;
}

static void on_key_up(GtkEventControllerKey *c, guint val, guint code, GdkModifierType state, gpointer data) {
  if (typing) gtk_im_context_filter_keypress(im, gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(c)));
  goKey(gdk_keyval_to_lower(val), mods(state), 0);
}

static gboolean on_mods(GtkEventControllerKey *c, GdkModifierType state, gpointer data) {
  goMods(mods(state));
  return FALSE;
}

static void on_commit(GtkIMContext *c, char *s, gpointer data) { goText(0, s, strlen(s), 0); }

static void on_preedit(GtkIMContext *c, gpointer data) {
  char *s;
  int caret;
  gtk_im_context_get_preedit_string(c, &s, NULL, &caret);
  goText(1, s, strlen(s), g_utf8_offset_to_pointer(s, caret) - s);
  g_free(s);
}

// ---- how the user likes things ---------------------------------------------------------

static int dark = -1; // or what the desktop says
static double accent[3] = {-1};

static void appearance(void) {
  if (!window) return;
  GtkSettings *s = gtk_settings_get_default();
  int dpi = 0;
  gboolean animate = TRUE, prefer = FALSE;
  char *theme = NULL;
  g_object_get(s, "gtk-xft-dpi", &dpi, "gtk-enable-animations", &animate, "gtk-theme-name", &theme,
               "gtk-application-prefer-dark-theme", &prefer, NULL);
  int is_dark = dark >= 0 ? dark : prefer || (theme && strstr(theme, "dark")) || (theme && strstr(theme, "Dark"));
  g_free(theme);
  double hz = 60;
  GdkSurface *surface = window ? gtk_native_get_surface(GTK_NATIVE(window)) : NULL;
  GdkMonitor *m = surface ? gdk_display_get_monitor_at_surface(gdk_display_get_default(), surface) : NULL;
  if (m && gdk_monitor_get_refresh_rate(m) > 0) hz = gdk_monitor_get_refresh_rate(m) / 1000.0;
  uint32_t color = accent[0] < 0 ? 0
                                 : 0xff000000u | (uint32_t)(accent[0] * 255 + .5) << 16 |
                                       (uint32_t)(accent[1] * 255 + .5) << 8 | (uint32_t)(accent[2] * 255 + .5);
  goAppearance(is_dark, dpi > 0 ? dpi / 1024.0 / 96 : 1, !animate, color, hz);
}

static void setting(const char *key, GVariant *v) {
  while (g_variant_is_of_type(v, G_VARIANT_TYPE_VARIANT)) v = g_variant_get_variant(v); // leaks a little, once
  if (!strcmp(key, "color-scheme") && g_variant_is_of_type(v, G_VARIANT_TYPE_UINT32)) {
    guint32 n = g_variant_get_uint32(v);
    dark = n == 1 ? 1 : n == 2 ? 0 : -1;
  } else if (!strcmp(key, "accent-color") && g_variant_is_of_type(v, G_VARIANT_TYPE("(ddd)"))) {
    double r, g, b;
    g_variant_get(v, "(ddd)", &r, &g, &b);
    gboolean ok = r >= 0 && r <= 1 && g >= 0 && g <= 1 && b >= 0 && b <= 1;
    accent[0] = ok ? r : -1, accent[1] = g, accent[2] = b;
  }
}

static void on_portal(GDBusProxy *p, char *sender, char *signal, GVariant *args, gpointer data) {
  if (strcmp(signal, "SettingChanged") || !g_variant_is_of_type(args, G_VARIANT_TYPE("(ssv)"))) return;
  const char *space, *key;
  GVariant *v;
  g_variant_get(args, "(&s&sv)", &space, &key, &v);
  if (!strcmp(space, "org.freedesktop.appearance")) setting(key, v), appearance();
  g_variant_unref(v);
}

static void on_read(GObject *o, GAsyncResult *r, gpointer key) {
  GVariant *v = g_dbus_proxy_call_finish(G_DBUS_PROXY(o), r, NULL), *in;
  if (!v) return; // it does not say
  g_variant_get(v, "(v)", &in);
  setting(key, in);
  g_variant_unref(in);
  g_variant_unref(v);
  appearance();
}

static void on_proxy(GObject *o, GAsyncResult *r, gpointer data) {
  GDBusProxy *p = g_dbus_proxy_new_for_bus_finish(r, NULL);
  if (!p) return; // no portal: GTK's settings have to do
  g_signal_connect(p, "g-signal", G_CALLBACK(on_portal), NULL);
  static const char *keys[] = {"color-scheme", "accent-color"};
  for (int i = 0; i < 2; i++)
    g_dbus_proxy_call(p, "Read", g_variant_new("(ss)", "org.freedesktop.appearance", keys[i]), 0, 1000, NULL, on_read,
                      (gpointer)keys[i]);
}

// ---- the window --------------------------------------------------------------------------

static gboolean on_close(GtkWindow *w, gpointer data) {
  g_main_loop_quit(loop);
  return TRUE;
}

static void on_active(GObject *o, GParamSpec *p, gpointer data) {
  gboolean on = gtk_window_is_active(window);
  if (typing) on ? gtk_im_context_focus_in(im) : gtk_im_context_focus_out(im);
  goActive(on);
}

static void on_scale(GObject *o, GParamSpec *p, gpointer data) { resized(VIEW); }

// The second time, gtk_init_check has only good news.
int muiInit(void) { return gtk_init_check() && gdk_display_get_default(); }

void muiOpen(const char *title, int w, int h, int min_w, int min_h) {
  loop = g_main_loop_new(NULL, FALSE);
  window = GTK_WINDOW(gtk_window_new());
  gtk_window_set_title(window, title);
  view = g_object_new(mui_view_get_type(), "hexpand", TRUE, "vexpand", TRUE, NULL);
  // Not as the window's size, which on Wayland is with the title bar.
  VIEW->want_w = w, VIEW->want_h = h;
  gtk_window_set_child(window, view);
  if (min_w > 0 || min_h > 0) gtk_widget_set_size_request(view, MAX(min_w, 1), MAX(min_h, 1));

  GtkEventController *c = gtk_event_controller_legacy_new();
  g_signal_connect(c, "event", G_CALLBACK(on_event), NULL);
  gtk_widget_add_controller(view, c);
  c = gtk_event_controller_motion_new();
  g_signal_connect(c, "leave", G_CALLBACK(on_leave), NULL);
  gtk_widget_add_controller(view, c);
  c = gtk_event_controller_scroll_new(GTK_EVENT_CONTROLLER_SCROLL_BOTH_AXES | GTK_EVENT_CONTROLLER_SCROLL_KINETIC);
  g_signal_connect(c, "scroll", G_CALLBACK(on_scroll), NULL);
  g_signal_connect(c, "decelerate", G_CALLBACK(on_decelerate), NULL);
  gtk_widget_add_controller(view, c);
  c = gtk_event_controller_key_new();
  gtk_event_controller_set_propagation_phase(c, GTK_PHASE_CAPTURE); // before the window moves the focus
  g_signal_connect(c, "key-pressed", G_CALLBACK(on_key), NULL);
  g_signal_connect(c, "key-released", G_CALLBACK(on_key_up), NULL);
  g_signal_connect(c, "modifiers", G_CALLBACK(on_mods), NULL);
  gtk_widget_add_controller(GTK_WIDGET(window), c);

  im = gtk_im_multicontext_new();
  gtk_im_context_set_client_widget(im, view);
  g_signal_connect(im, "commit", G_CALLBACK(on_commit), NULL);
  g_signal_connect(im, "preedit-changed", G_CALLBACK(on_preedit), NULL);

  g_signal_connect(window, "close-request", G_CALLBACK(on_close), NULL);
  g_signal_connect(window, "notify::is-active", G_CALLBACK(on_active), NULL);
  g_signal_connect(view, "notify::scale-factor", G_CALLBACK(on_scale), NULL);
  gtk_widget_realize(GTK_WIDGET(window));

  static gboolean watching;
  if (watching) return; // for the window before
  watching = TRUE;
  GtkSettings *s = gtk_settings_get_default();
  static const char *watch[] = {"notify::gtk-xft-dpi", "notify::gtk-enable-animations", "notify::gtk-theme-name",
                                "notify::gtk-application-prefer-dark-theme"};
  for (int i = 0; i < 4; i++) g_signal_connect(s, watch[i], G_CALLBACK(appearance), NULL);
  g_dbus_proxy_new_for_bus(G_BUS_TYPE_SESSION, G_DBUS_PROXY_FLAGS_DO_NOT_LOAD_PROPERTIES, NULL,
                           "org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop",
                           "org.freedesktop.portal.Settings", NULL, on_proxy, NULL);
}

void muiRun(void) {
  appearance();
  gtk_window_present(window);
  gtk_widget_grab_focus(view);
  g_main_loop_run(loop);
}

void muiClose(void) {
  gtk_im_context_set_client_widget(im, NULL);
  gtk_window_destroy(window);
  while (g_main_context_iteration(NULL, FALSE)) {
  }
  g_clear_object(&im);
  g_clear_pointer(&loop, g_main_loop_unref);
  window = NULL, view = NULL, typing = FALSE;
}

static gboolean on_wake(gpointer data) {
  goTick();
  return G_SOURCE_REMOVE;
}

// Input and drawing come first. Otherwise, when drawing takes longer than the
// display's refresh, there would always be another frame to make instead.
void muiWake(void) { g_idle_add_full(GDK_PRIORITY_REDRAW + 1, on_wake, NULL, NULL); }

static gboolean on_stop(gpointer data) {
  if (loop) g_main_loop_quit(loop);
  return G_SOURCE_REMOVE;
}

void muiStop(void) { g_idle_add_full(G_PRIORITY_DEFAULT, on_stop, NULL, NULL); }

void muiSetCursor(const char *name) { gtk_widget_set_cursor_from_name(view, name); }

void muiSetClipboard(const char *s, int n) {
  char *copy = g_strndup(s, n);
  gdk_clipboard_set_text(gtk_widget_get_clipboard(view), copy);
  g_free(copy);
}

static void on_paste(GObject *o, GAsyncResult *r, gpointer data) {
  char *s = gdk_clipboard_read_text_finish(GDK_CLIPBOARD(o), r, NULL);
  if (s) goText(2, s, strlen(s), 0);
  g_free(s);
}

void muiReadClipboard(void) { gdk_clipboard_read_text_async(gtk_widget_get_clipboard(view), NULL, on_paste, NULL); }

void muiTextInput(int on, double x, double y, double w, double h) {
  if (on != typing) {
    typing = on;
    if (!on) gtk_im_context_reset(im);
    on ? gtk_im_context_focus_in(im) : gtk_im_context_focus_out(im);
  }
  if (on) gtk_im_context_set_cursor_location(im, &(GdkRectangle){x, y, MAX(w, 1), h});
}

// ---- drawing --------------------------------------------------------------------------------

static gboolean on_render(GtkGLArea *a, GdkGLContext *c, gpointer data) {
  goRender();
  return TRUE;
}

int muiOpenGL(char *err, int max) {
  GtkWidget *a = gtk_gl_area_new();
  gtk_gl_area_set_auto_render(GTK_GL_AREA(a), FALSE);
  gtk_gl_area_set_required_version(GTK_GL_AREA(a), 3, 0);
#if GTK_CHECK_VERSION(4, 12, 0)
  gtk_gl_area_set_allowed_apis(GTK_GL_AREA(a), GDK_GL_API_GL | GDK_GL_API_GLES);
#endif
  gtk_widget_set_can_target(a, FALSE);
  gtk_widget_set_parent(a, view);
  gtk_widget_realize(a);
  GError *e = gtk_gl_area_get_error(GTK_GL_AREA(a));
  if (e) {
    g_strlcpy(err, e->message, max);
    gtk_widget_unparent(a);
    return 0;
  }
  g_signal_connect(a, "render", G_CALLBACK(on_render), NULL);
  VIEW->gl = a;
  g_clear_object(&VIEW->picture);
  gtk_widget_queue_allocate(view);
  gtk_gl_area_make_current(GTK_GL_AREA(a));
  return 1;
}

void muiCurrentGL(void) {
  if (VIEW->gl) gtk_gl_area_make_current(GTK_GL_AREA(VIEW->gl));
}

void muiCloseGL(void) { g_clear_pointer(&VIEW->gl, gtk_widget_unparent); }

void muiQueueGL(void) {
  if (VIEW->gl) gtk_gl_area_queue_render(GTK_GL_AREA(VIEW->gl));
}

// muiLookup finds an OpenGL function, by whichever of its two ways the
// context that is current was made with.
uintptr_t muiLookup(const char *name) {
  static void *(*get)(const char *);
  if (!get) {
    void *egl = dlopen("libEGL.so.1", RTLD_NOW);
    void *(*current)(void) = egl ? dlsym(egl, "eglGetCurrentContext") : NULL;
    if (current && current()) {
      get = dlsym(egl, "eglGetProcAddress");
    } else {
      void *gl = dlopen("libGL.so.1", RTLD_NOW);
      get = gl ? dlsym(gl, "glXGetProcAddressARB") : NULL;
    }
  }
  return get ? (uintptr_t)get(name) : 0;
}

void muiShowPixels(const void *pix, int w, int h) {
  GBytes *b = g_bytes_new(pix, (gsize)w * h * 4);
  g_clear_object(&VIEW->picture);
  VIEW->picture = gdk_memory_texture_new(w, h, GDK_MEMORY_R8G8B8A8_PREMULTIPLIED, b, (gsize)w * 4);
  g_bytes_unref(b);
  gtk_widget_queue_draw(view);
}

void muiHidePixels(void) { g_clear_object(&VIEW->picture); }

// ---- text ---------------------------------------------------------------------------------------

static PangoContext *pango;
static GHashTable *layouts; // by font
static GHashTable *aliases; // family as registered -> as the file calls it

static PangoLayout *layout_of(int font, const char *s, int n) {
  PangoLayout *l = g_hash_table_lookup(layouts, GINT_TO_POINTER(font));
  if (l) pango_layout_set_text(l, s, n);
  return l;
}

void muiDefineFont(int id, const char *family, double size, int weight, int italic, MuiMetrics *out) {
  if (!pango) {
    pango = pango_font_map_create_context(pango_cairo_font_map_get_default());
    // Text is as wide at any scale, and never colored at its edges.
    cairo_font_options_t *o = cairo_font_options_create();
    cairo_font_options_set_antialias(o, CAIRO_ANTIALIAS_GRAY);
    cairo_font_options_set_hint_metrics(o, CAIRO_HINT_METRICS_OFF);
    cairo_font_options_set_hint_style(o, CAIRO_HINT_STYLE_SLIGHT);
    pango_cairo_context_set_font_options(pango, o);
    cairo_font_options_destroy(o);
    pango_context_set_round_glyph_positions(pango, FALSE);
    layouts = g_hash_table_new_full(NULL, NULL, NULL, g_object_unref);
  }
  PangoFontDescription *d = NULL;
  if (*family) {
    const char *real = aliases ? g_hash_table_lookup(aliases, family) : NULL;
    d = pango_font_description_new();
    pango_font_description_set_family(d, real ? real : family);
  } else {
    char *name = NULL; // the desktop's own, such as "Cantarell 11"
    g_object_get(gtk_settings_get_default(), "gtk-font-name", &name, NULL);
    d = pango_font_description_from_string(name ? name : "sans");
    g_free(name);
  }
  pango_font_description_set_absolute_size(d, size * PANGO_SCALE);
  pango_font_description_set_weight(d, weight);
  pango_font_description_set_style(d, italic ? PANGO_STYLE_ITALIC : PANGO_STYLE_NORMAL);
  PangoLayout *l = pango_layout_new(pango);
  pango_layout_set_font_description(l, d);
  pango_layout_set_single_paragraph_mode(l, TRUE);
  g_hash_table_replace(layouts, GINT_TO_POINTER(id), l);
  PangoFontMetrics *m = pango_context_get_metrics(pango, d, NULL);
  out->ascent = (double)pango_font_metrics_get_ascent(m) / PANGO_SCALE;
  out->descent = (double)pango_font_metrics_get_descent(m) / PANGO_SCALE;
  pango_font_metrics_unref(m);
  pango_font_description_free(d);
}

int muiRegisterFont(const char *family, const char *file) {
  int count = 0;
  FcPattern *p = FcFreeTypeQuery((const FcChar8 *)file, 0, NULL, &count);
  if (!p) return 0;
  FcChar8 *name;
  if (FcPatternGetString(p, FC_FAMILY, 0, &name) == FcResultMatch) {
    if (!aliases) aliases = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
    g_hash_table_replace(aliases, g_strdup(family), g_strdup((char *)name));
  }
  FcPatternDestroy(p);
  int ok = FcConfigAppFontAddFile(NULL, (const FcChar8 *)file);
  pango_fc_font_map_config_changed(PANGO_FC_FONT_MAP(pango_cairo_font_map_get_default()));
  return ok;
}

double muiTextWidth(int font, const char *s, int n) {
  PangoLayout *l = layout_of(font, s, n);
  PangoRectangle r = {0};
  if (l) pango_layout_get_extents(l, NULL, &r);
  return (double)r.width / PANGO_SCALE;
}

int muiClusters(int font, const char *s, int n, MuiCluster *out, int max) {
  PangoLayout *l = layout_of(font, s, n);
  if (!l) return 0;
  int chars, count = 0;
  const PangoLogAttr *a = pango_layout_get_log_attrs_readonly(l, &chars);
  // In text aligned to the right, which it is if it begins so, the line may
  // not begin at 0.
  PangoRectangle all;
  pango_layout_get_extents(l, NULL, &all);
  const char *p = s;
  for (int i = 0; i < chars - 1 && count < max; i++, p = g_utf8_next_char(p)) {
    if (!a[i].is_cursor_position) continue;
    PangoRectangle r;
    pango_layout_index_to_pos(l, p - s, &r);
    MuiCluster *c = &out[count++];
    c->start = p - s;
    c->rtl = r.width < 0;
    double x0 = (double)(r.x - all.x) / PANGO_SCALE, x1 = (double)(r.x + r.width - all.x) / PANGO_SCALE;
    c->left = MIN(x0, x1), c->right = MAX(x0, x1);
  }
  return count;
}

void muiTextBox(int font, const char *s, int n, double scale, MuiBox *out) {
  PangoLayout *l = layout_of(font, s, n);
  *out = (MuiBox){0};
  if (!l) return;
  PangoRectangle ink, all;
  pango_layout_get_extents(l, &ink, &all);
  if (ink.width <= 0 || ink.height <= 0) return;
  double k = scale / PANGO_SCALE, base = pango_layout_get_baseline(l);
  out->left = floor((ink.x - all.x) * k) - 1;
  out->top = floor((ink.y - base) * k) - 1;
  out->w = ceil((ink.x - all.x + ink.width) * k) + 1 - out->left;
  out->h = ceil((ink.y - base + ink.height) * k) + 1 - out->top;
}

void muiDrawText(int font, const char *s, int n, double scale, uint32_t rgba, const MuiBox *box, void *pix) {
  PangoLayout *l = layout_of(font, s, n);
  if (!l) return;
  PangoRectangle all;
  pango_layout_get_extents(l, NULL, &all);
  cairo_surface_t *to = cairo_image_surface_create_for_data(pix, CAIRO_FORMAT_ARGB32, box->w, box->h, box->w * 4);
  cairo_t *c = cairo_create(to);
  cairo_translate(c, -box->left, -box->top);
  cairo_scale(c, scale, scale);
  cairo_set_source_rgba(c, (rgba >> 24) / 255.0, (rgba >> 16 & 255) / 255.0, (rgba >> 8 & 255) / 255.0, (rgba & 255) / 255.0);
  cairo_move_to(c, -(double)all.x / PANGO_SCALE, -(double)pango_layout_get_baseline(l) / PANGO_SCALE);
  pango_cairo_show_layout(c, l);
  cairo_destroy(c);
  cairo_surface_destroy(to);
}
