// The browser side of the native renderer: owns the DOM elements and applies
// the batches that package scene encodes. See scene.go for the wire format and
// host.go for the event kinds; the numbers here must match.
globalThis.microuiHost = function () {
  "use strict";

  const VIEWPORT = 2, ACTION = 3, SCROLL = 4, MOVE = 5, DOWN = 6, UP = 7, SCROLLBAR = 8,
    EDIT = 9, FOCUS = 10, GESTURE = 11, BACK = 12, URL_IS = 13, SLIDE = 14, KEYBOARD = 15, APPEARANCE = 17, DRAG = 18, PULL = 19, DISMISS = 20;
  const GROUP = 1, CLIP = 2, SCROLLER = 3, BUTTON = 4, BOX = 5, TEXT = 6, ICON = 7,
    FIELD = 8, AREA = 9, VIEW = 10, IMAGE = 11,
    SLIDER = 12, DATE = 13, ZOOM_IN = 14;
  const LOADING = 1, DISABLED = 2, PLATFORM = 4, CENTER = 8, RIGHT = 16, FOCUSED = 32,
    INERT = 64, PRESSABLE = 128, LONG_PRESS = 256, CLIPPED = 512, SELECTED = 1024, DRAGGABLE = 2048, SWIPE_SHIFT = 16;
  const NO_CORRECT = 1 << 16, PASSWORD = 1 << 17, READ_ONLY = 1 << 18, SELECT_ON_FOCUS = 1 << 19;
  // Attributes by the value of microui.Keyboard, ReturnKey, Caps and Autofill.
  const inputModes = ["text", "email", "url", "numeric", "decimal", "tel", "search"];
  const enterKeys = ["", "done", "go", "next", "search", "send"];
  const capitals = ["sentences", "none", "words", "characters"];
  const completes = ["off", "username", "current-password", "new-password", "one-time-code",
    "email", "name", "tel", "street-address"];

  const css = `
.mui, .mui * { box-sizing: border-box; }
.mui { position: fixed; inset: 0; overflow: hidden; contain: strict;
  touch-action: manipulation; -webkit-tap-highlight-color: transparent;
  -webkit-user-select: none; user-select: none; -webkit-text-size-adjust: none; }
.mui.in { position: relative; inset: auto; width: 100%; height: 100%; }
.mui-v { position: absolute; left: 0; top: 0; margin: 0; padding: 0; contain: layout style; }
.mui-c { overflow: hidden; }
.mui-s { overflow: hidden auto; scrollbar-width: thin; scrollbar-color: #8888 transparent; overscroll-behavior: contain; -webkit-overflow-scrolling: touch; }
.mui-t { white-space: pre; }
.mui-i { pointer-events: none; overflow: visible; fill: none; }
.mui-b { display: flex; align-items: center; gap: 8px; overflow: hidden; white-space: pre;
  touch-action: manipulation; -webkit-user-select: none; user-select: none; }
.mui-b.themed { -webkit-appearance: none; appearance: none; cursor: pointer;
  border: 0 solid var(--border); background: var(--fill); color: var(--ink);
  transition: background-color .12s, transform .12s; }
.mui-b.themed:focus-visible { outline: 2px solid var(--ink); outline-offset: -4px; }
@media (hover: hover) { .mui-b.themed:enabled:hover { background: var(--hover); } }
.mui-b.themed:enabled:active, .mui-b.themed:enabled:hover:active {
  background: var(--press); transform: scale(.98); transition-duration: 0s; }
.mui-b.dim { opacity: .45; cursor: default; }
.mui-b.busy { pointer-events: none; }
.mui-b.busy::before { content: ""; flex: none; width: 1.1em; height: 1.1em; border-radius: 50%;
  border: 2px solid currentColor; border-right-color: transparent;
  animation: mui-spin .8s linear infinite; }
.mui-r { margin: 0; touch-action: pan-y; accent-color: var(--accent); cursor: pointer; }
.mui-f.themed[type=date] { color-scheme: inherit; }
.mui-m { user-select: none; -webkit-user-drag: none; pointer-events: none; }
.mui-z { overflow: hidden; outline: none; cursor: zoom-in; touch-action: pan-x pan-y; }
.mui-z:focus-visible { outline: 2px solid currentColor; outline-offset: -2px; }
.mui-z.in { cursor: grab; touch-action: none; }
.mui-z.in:active { cursor: grabbing; }
.mui-z img { display: block; width: 100%; height: 100%; object-fit: contain; transform-origin: 0 0; }
.mui-p { cursor: pointer; }
.mui-p:focus-visible { outline: 2px solid currentColor; outline-offset: -2px; }
.mui-p:active:not(.mui-moving, :has(.mui-b:active, .mui-p:active, .mui-moving)) { opacity: .7; }
.mui-f { display: block; resize: none; scrollbar-width: thin; scrollbar-color: #8888 transparent; -webkit-user-select: text; user-select: text; }
.mui-f.themed { -webkit-appearance: none; appearance: none; outline: none;
  border: 0 solid var(--border); background: var(--fill); color: var(--ink);
  caret-color: var(--accent); transition: background-color .12s, box-shadow .12s; }
.mui-f.themed::placeholder { color: var(--ink); opacity: .45; }
.mui-f.themed::selection { background: var(--select); color: var(--ink); }
@media (hover: hover) { .mui-f.themed:enabled:hover { background: var(--hover); } }
.mui-f.themed:enabled:focus { background: var(--press); box-shadow: inset 0 0 0 1.5px var(--accent); }
.mui-f.dim { opacity: .45; }
@keyframes mui-spin { to { transform: rotate(1turn); } }
@media (prefers-reduced-motion: reduce) {
  .mui-b.themed, .mui-f.themed { transition: none; }
  .mui-b.busy::before { animation-duration: 3s; } }
.mui-bar { position: fixed; visibility: hidden; pointer-events: none;
  width: 100px; height: 100px; overflow-y: scroll; }
.mui-probe { position: fixed; visibility: hidden; pointer-events: none;
  padding: env(safe-area-inset-top) env(safe-area-inset-right)
           env(safe-area-inset-bottom) env(safe-area-inset-left); }`;

  const style = document.createElement("style");
  style.textContent = css;
  document.head.append(style);

  const given = document.getElementById("microui");
  const root = document.createElement("div");
  root.className = given ? "mui in" : "mui";
  (given || document.body).append(root);
  const probe = document.createElement("div");
  probe.className = "mui-probe";
  root.append(probe);
  const barProbe = document.createElement("div");
  barProbe.className = "mui-s mui-bar";
  root.append(barProbe);

  // views[slot] = {el, kind, slot, body: where children go}
  const views = [{ el: root, kind: 1, slot: 0, body: root }];
  const fonts = [];
  const measure = document.createElement("canvas").getContext("2d");
  const utf8 = new TextDecoder();
  const px = (n) => n + "px";
  const off = new AbortController();
  let emit = () => {};
  const send = (kind, slot, a = 0, b = 0, c = 0, d = 0, e = 0, f = 0, text = "") =>
    emit(kind, slot, a, b, c, d, e, f, text);

  // ---- text ---------------------------------------------------------------

  function defineFont(id, size, weight, italic, family) {
    const face = (family ? JSON.stringify(family) + ", " : "") +
      'system-ui, -apple-system, "Segoe UI", Roboto, sans-serif';
    const f = { css: `${italic ? "italic " : ""}${weight} ${size}px ${face}`, height: Math.ceil(size * 1.25) };
    fonts[id] = f;
    return f.height;
  }

  const darkColors = matchMedia("(prefers-color-scheme: dark)");

  function appearance() {
    const size = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
    send(APPEARANCE, 0, darkColors.matches ? 1 : 0, size / 16);
  }

  function registerFont(family, bytes) {
    const f = new FontFace(family, bytes);
    document.fonts.add(f);
    f.load().then(appearance, (e) => console.error("microui: cannot load font", family, e));
  }

  function textWidth(id, s) {
    measure.font = fonts[id].css;
    return measure.measureText(s).width;
  }

  // ---- views --------------------------------------------------------------

  const SVG = "http://www.w3.org/2000/svg";
  // Icons, drawn in a 24 by 24 box, and the addresses of images, both by id.
  const icons = [], images = [];
  const defineIcon = (id, d, solid) => { icons[id] = { d, solid }; };
  const defineImage = (id, bytes) => { images[id] = URL.createObjectURL(new Blob([bytes])); };

  function create(slot, kind) {
    const v = { el: null, kind, slot, body: null };
    let name = "mui-v";
    switch (kind) {
      case BUTTON: {
        const b = v.el = document.createElement("button");
        b.type = "button";
        v.label = document.createElement("span");
        b.append(v.label);
        b.addEventListener("click", (ev) => {
          if (v.busy || v.slot < 0) return;
          const o = root.getBoundingClientRect(), r = b.getBoundingClientRect();
          // A click made by the keyboard has no position.
          const x = ev.detail ? ev.clientX : r.left + r.width / 2;
          const y = ev.detail ? ev.clientY : r.top + r.height / 2;
          send(ACTION, v.slot, x - o.left, y - o.top, ev.pointerType === "touch" ? 1 : 0);
        });
        name += " mui-b";
        break;
      }
      case IMAGE:
        v.el = document.createElement("img");
        v.el.decoding = "async";
        v.el.draggable = false;
        name += " mui-m";
        break;
      case ZOOM_IN:
        v.el = document.createElement("div");
        v.image = document.createElement("img");
        v.image.decoding = "async";
        v.image.draggable = false;
        v.image.className = "mui-m";
        v.el.append(v.image);
        v.el.tabIndex = 0;
        zoomable(v);
        name += " mui-z";
        break;
      case SLIDER:
        v.el = document.createElement("input");
        v.el.type = "range";
        v.el.min = 0;
        v.el.max = 1;
        v.el.step = "any";
        v.el.addEventListener("input", () => { if (v.slot >= 0) send(SLIDE, v.slot, +v.el.value); });
        name += " mui-r";
        break;
      case DATE:
        v.el = document.createElement("input");
        v.el.type = "date";
        v.el.addEventListener("change", () => {
          if (v.slot >= 0 && v.el.value) send(EDIT, v.slot, 0, 0, 0, 0, 0, 0, v.el.value);
        });
        name += " mui-f";
        break;
      case FIELD:
      case AREA: {
        const f = v.el = document.createElement(kind === FIELD ? "input" : "textarea");
        f.dir = "auto"; // right-to-left text starts on the right
        f.addEventListener("input", () => {
          if (v.slot >= 0) send(EDIT, v.slot, 0, 0, 0, 0, 0, 0, f.value);
        });
        f.addEventListener("keydown", (ev) => {
          // While an input method is composing, Enter picks a candidate.
          if (ev.key !== "Enter" || ev.isComposing || ev.keyCode === 229 || v.slot < 0) return;
          if (kind === AREA && !ev.ctrlKey && !ev.metaKey) return;
          ev.preventDefault();
          const o = root.getBoundingClientRect(), r = f.getBoundingClientRect();
          send(ACTION, v.slot, r.left + r.width / 2 - o.left, r.top + r.height / 2 - o.top);
        });
        f.addEventListener("focus", () => {
          if (v.slot < 0) return;
          if (v.selectOnFocus) f.select();
          send(FOCUS, v.slot, 1);
        });
        f.addEventListener("blur", () => { if (v.slot >= 0) send(FOCUS, v.slot, 0); });
        name += " mui-f";
        break;
      }
      case ICON: {
        v.el = document.createElementNS(SVG, "svg");
        v.el.setAttribute("viewBox", "0 0 24 24");
        v.el.setAttribute("aria-hidden", "true");
        v.path = document.createElementNS(SVG, "path");
        v.path.setAttribute("stroke-width", "2");
        v.path.setAttribute("stroke-linecap", "round");
        v.path.setAttribute("stroke-linejoin", "round");
        v.path.setAttribute("stroke", "currentColor");
        v.el.append(v.path);
        name += " mui-i";
        break;
      }
      case SCROLLER: {
        const e = v.el = document.createElement("div");
        v.body = document.createElement("div");
        v.body.className = "mui-v";
        e.append(v.body);
        e.tabIndex = 0;
        e.style.outline = "none";
        e.addEventListener("scroll", () => {
          if (v.slot < 0) return;
          // Rubber-banding goes out of range; report the offset it returns to.
          const x = Math.min(Math.max(e.scrollLeft, 0), e.scrollWidth - e.clientWidth);
          const y = Math.min(Math.max(e.scrollTop, 0), e.scrollHeight - e.clientHeight);
          send(SCROLL, v.slot, x, y);
        }, { passive: true });
        name += " mui-s";
        break;
      }
      default:
        v.el = document.createElement("div");
        if (kind === CLIP) name += " mui-c";
        if (kind === TEXT) name += " mui-t";
    }
    v.el.setAttribute("class", name);
    v.body ||= v.el;
    return v;
  }

  const isField = (v) => v.kind === FIELD || v.kind === AREA || v.kind === DATE;

  function setState(v, st) {
    const b = v.el, themed = !(st & PLATFORM);
    v.busy = !!(st & LOADING);
    b.disabled = !!(st & DISABLED);
    b.classList.toggle("themed", themed);
    b.classList.toggle("busy", v.busy);
    b.classList.toggle("dim", themed && b.disabled);
    b.setAttribute("aria-busy", v.busy);
    b.style.justifyContent = st & CENTER ? "center" : st & RIGHT ? "flex-end" : "flex-start";
    b.style.padding = themed ? `0 ${v.pad}px` : "";
    v.themed = themed;
    shape(v);
    b.style.font = themed && v.font ? v.font.css : "";
  }

  // The field to focus or blur once the whole batch is applied. Moving from one
  // field to another must not pass through neither: on a phone, the keyboard
  // would go and come back.
  let focusOn = null, focusOff = null;

  function setField(v, st) {
    const f = v.el, themed = v.themed = !(st & PLATFORM);
    f.disabled = !!(st & DISABLED);
    f.classList.toggle("themed", themed);
    f.classList.toggle("dim", themed && f.disabled);
    f.style.textAlign = st & CENTER ? "center" : st & RIGHT ? "right" : "";
    f.style.font = themed && v.font ? v.font.css : "";
    if (v.kind === AREA) f.style.lineHeight = "1.375";
    shape(v);
  }

  function setTraits(v, t) {
    const f = v.el, set = (name, value) => value ? f.setAttribute(name, value) : f.removeAttribute(name);
    if (v.kind === FIELD) f.type = t & PASSWORD ? "password" : "text";
    set("inputmode", inputModes[t & 15]);
    set("enterkeyhint", enterKeys[(t >> 4) & 15]);
    set("autocapitalize", t & PASSWORD ? "none" : capitals[(t >> 8) & 15]);
    set("autocomplete", completes[(t >> 12) & 15]);
    const fix = !(t & (NO_CORRECT | PASSWORD));
    set("autocorrect", fix ? "on" : "off");
    f.spellcheck = fix;
    f.readOnly = !!(t & READ_ONLY);
    v.selectOnFocus = !!(t & SELECT_ON_FOCUS);
  }

  // setValue replaces a field's text, leaving the caret where it was.
  function setValue(f, str) {
    if (f.value === str) return;
    const from = f.selectionStart, to = f.selectionEnd, dir = f.selectionDirection;
    f.value = str;
    if (document.activeElement === f && f.type !== "date") f.setSelectionRange(from, to, dir);
  }

  // The app's address is kept after the #, so that any web server will do.
  const address = () => decodeURI(location.hash.slice(1)) || "/";

  function setURL(path, delta) {
    if (delta > 0) history.pushState(null, "", "#" + encodeURI(path));
    else if (delta < 0) history.go(delta);
    else history.replaceState(null, "", "#" + encodeURI(path));
  }

  function setClipboard(text) {
    if (navigator.clipboard && isSecureContext) {
      navigator.clipboard.writeText(text).catch(() => {});
      return;
    }
    // Pages not served securely only have the old way, through a selection.
    const was = document.activeElement, t = document.createElement("textarea");
    t.value = text;
    t.style.position = "fixed";
    t.style.opacity = "0";
    document.body.append(t);
    t.select();
    document.execCommand("copy");
    t.remove();
    was?.focus?.();
  }

  // Only content that is really wider scrolls sideways. Left to itself, the
  // browser would also do so for the moment between a vertical scrollbar
  // appearing and the layout making room for it.
  function overflow(v) { v.el.style.overflowX = v.content > v.width ? "auto" : "hidden"; }

  function shape(v) {
    const s = v.el.style, themed = v.themed !== false;
    s.borderRadius = themed ? px(v.radius || 0) : "";
    s.borderWidth = themed && v.bordered ? "1px" : "";
    if (!isField(v)) return;
    // The padding is from the field's edge: the border is in it. Otherwise
    // the lines of a text area just as tall as they are have 2px too little
    // room, and it gets a scrollbar.
    const pad = Math.max((v.pad || 0) - (v.bordered ? 1 : 0), 0);
    s.padding = !themed ? "" : v.kind === AREA ? px(pad) : `0 ${pad}px`;
  }

  // ---- views with an appearance ---------------------------------------------

  const curves = ["cubic-bezier(.2,.8,.2,1)", "cubic-bezier(.45,0,.55,1)", "linear", "cubic-bezier(.34,1.4,.64,1)"];
  const roles = ["", "button", "checkbox", "switch", "tab", "heading", "img", "dialog"];
  const FADE = 1, ZOOM = 2, LEFT = 4, RIGHT_EDGE = 8, TOP = 16, BOTTOM = 32, NEAR = 64;
  const calm = matchMedia("(prefers-reduced-motion: reduce)");

  const poseOf = (v) => v.pose || (v.pose = { alpha: 1, scale: 1, turn: 0, x: 0, y: 0 });

  // transform returns a view's CSS transform, moved by (x, y) and scaled.
  function transform(v, x = "0px", y = "0px", scale = 1) {
    const p = poseOf(v), k = p.scale * scale;
    const move = x === "0px" && y === "0px" ? "" : `translate(${x}, ${y}) `;
    return move + (p.x || p.y ? `translate(${p.x}px, ${p.y}px) ` : "") +
      (p.turn ? `rotate(${p.turn}deg) ` : "") + (k !== 1 ? `scale(${k})` : "");
  }

  // away returns how a view looks where an effect takes it.
  function away(v, effect) {
    const look = {};
    if (calm.matches) effect &= FADE;
    if (effect & FADE) look.opacity = 0;
    const far = effect & NEAR ? "24px" : "100%", minus = effect & NEAR ? "-24px" : "-100%";
    const x = effect & LEFT ? minus : effect & RIGHT_EDGE ? far : "0px";
    const y = effect & TOP ? minus : effect & BOTTOM ? far : "0px";
    if (effect & ~(FADE | NEAR)) look.transform = transform(v, x, y, effect & ZOOM ? 0.92 : 1) || "none";
    return look;
  }

  function enter(v) {
    const m = v.motion;
    if (!m?.enter) return;
    v.el.animate([away(v, m.enter), {}], { duration: m.ms, easing: curves[m.curve] });
  }

  // exit plays a view's exit animation, if it has one, and removes it.
  function exit(v, ms) {
    const el = v.el, m = v.motion;
    el.inert = true;
    el.style.pointerEvents = "none";
    if (m?.exit) el.animate([{}, away(v, m.exit)], { duration: m.ms, easing: curves[m.curve], fill: "forwards" });
    setTimeout(() => el.remove(), ms);
  }

  function setPose(v) {
    const p = poseOf(v), s = v.el.style;
    s.opacity = p.alpha === 1 ? "" : p.alpha;
    s.transform = transform(v);
  }

  function setMotion(v) {
    const m = v.motion, t = m.change && !calm.matches ? `${m.ms}ms ${curves[m.curve]}` : "";
    v.el.style.transition = t && ["left", "top", "width", "height", "transform", "opacity", "background-color"]
      .map((p) => `${p} ${t}`).join(", ");
  }

  function setView(v, st) {
    const el = v.el, press = !!(st & PRESSABLE), on = !!(st & SELECTED);
    v.state = st;
    v.swipe = st >>> SWIPE_SHIFT;
    el.inert = !!(st & INERT);
    el.style.overflow = st & CLIPPED ? "hidden" : "";
    el.style.touchAction = v.swipe & 12 ? (v.swipe & 3 ? "none" : "pan-x") : v.swipe & 3 ? "pan-y" : "";
    // Listen only to what can be pressed, held, swiped or dragged. The rest is
    // most of what is on screen: pieces of controls, cards, rows.
    if (!v.touchable && (st & (PRESSABLE | LONG_PRESS | DRAGGABLE) || v.swipe)) {
      v.touchable = true;
      touchable(v);
    }
    // The browser waits for a listener that may keep it from scrolling before
    // it scrolls, so only what can be dragged has one.
    if (st & DRAGGABLE && !v.dragged) {
      v.dragged = true;
      el.addEventListener("touchmove", v.holdStill, { passive: false });
    }
    el.classList.toggle("mui-p", press);
    if (press) el.tabIndex = 0; else el.removeAttribute("tabindex");
    const role = roles[v.role || 0] || (press ? "button" : "");
    if (role) el.setAttribute("role", role); else el.removeAttribute("role");
    for (const a of ["aria-checked", "aria-selected", "aria-pressed"]) el.removeAttribute(a);
    if (role === "checkbox" || role === "switch") el.setAttribute("aria-checked", on);
    else if (role === "tab") el.setAttribute("aria-selected", on);
    else if (on) el.setAttribute("aria-pressed", true);
  }

  // at returns where an event happened, in layout units.
  function at(ev, el) {
    const o = root.getBoundingClientRect(), r = el.getBoundingClientRect();
    // One made by the keyboard has no position.
    return ev.detail ? [ev.clientX - o.left, ev.clientY - o.top]
      : [r.left + r.width / 2 - o.left, r.top + r.height / 2 - o.top];
  }

  // The view being dragged, if any: {follow}, which puts it under the finger.
  let lifted = null;

  const RIGHTWARD = 2, LEFTWARD = 1, DOWNWARD = 8, UPWARD = 4; // microui.Swipe
  const buzz = () => navigator.vibrate?.(10);

  // Makes a view respond to presses, long presses, swipes and drags.
  function touchable(v) {
    const el = v.el;
    let start = null;     // where the pointer went down
    let swiping = false;  // the view is following it, as a swipe
    let held = 0;         // timer of a long press, or of picking the view up
    let swallow = false;  // the click to come is not one
    let mine_ = null;     // what lifted is while this view is being dragged
    let last = null;      // the pointer's position, while it is

    // Whatever was pressed is in this view and not in something in it that
    // responds itself.
    const others = ".mui-b, .mui-f, .mui-p, .mui-r, .mui-z";
    const mine = (ev) => [el, null].includes(ev.target.closest(others));
    const press = (ev) => {
      if (swallow) { swallow = false; return; }
      if (!(v.state & PRESSABLE) || v.slot < 0 || !mine(ev)) return;
      send(ACTION, v.slot, ...at(ev, el), ev.pointerType === "touch" ? 1 : 0);
    };
    el.addEventListener("click", press);
    el.addEventListener("keydown", (ev) => {
      if (ev.target !== el || (ev.key !== "Enter" && ev.key !== " ")) return;
      ev.preventDefault();
      press(ev);
    });
    el.addEventListener("contextmenu", (ev) => { if (v.state & (LONG_PRESS | DRAGGABLE)) ev.preventDefault(); });

    // ---- dragging it about

    // above is the view and what it is in, up to what scrolls: what has to be
    // on top for it to be.
    const above = () => {
      const all = [];
      for (let e = el; e && e !== root && !e.parentElement?.classList.contains("mui-s"); e = e.parentElement) all.push(e);
      return all;
    };
    const report = (phase) => {
      const o = root.getBoundingClientRect();
      if (v.slot >= 0) send(DRAG, v.slot, last.x - o.left, last.y - o.top, phase);
    };
    const follow = () => {
      const p = el.parentElement?.getBoundingClientRect();
      if (p) el.style.transform = transform(v, px(last.x - p.left - start.grabX - el.offsetLeft),
        px(last.y - p.top - start.grabY - el.offsetTop), 1.03);
    };
    const lift = (ev) => {
      const p = el.parentElement.getBoundingClientRect();
      last = { x: ev.clientX, y: ev.clientY };
      start.grabX = start.x - p.left - el.offsetLeft;
      start.grabY = start.y - p.top - el.offsetTop;
      swallow = true;
      lifted = mine_ = { follow };
      for (const e of above()) e.style.zIndex = 1000;
      el.classList.add("mui-moving"); // rather than being pressed
      el.style.transition = "box-shadow .15s";
      el.style.boxShadow = "0 8px 24px rgba(0, 0, 0, .4)";
      el.setPointerCapture(ev.pointerId);
      buzz();
      follow();
      report(1);
    };
    const drop = (phase) => {
      lifted = mine_ = null;
      report(phase);
      if (v.slot < 0) return;
      follow(); // from where it now belongs, which may be elsewhere
      const from = el.style.transform;
      el.style.transform = transform(v);
      el.style.boxShadow = "";
      if (v.motion) setMotion(v); else el.style.transition = "";
      el.animate([{ transform: from }, { transform: transform(v) || "none" }], { duration: 220, easing: curves[0] });
      setTimeout(() => { if (!mine_) for (const e of above()) e.style.zIndex = ""; }, 230);
    };
    // Keeps the page from scrolling under a finger that drags something.
    v.holdStill = (ev) => { if (mine_ || start?.grip) ev.preventDefault(); };

    // ---- touching it

    el.addEventListener("pointerdown", (ev) => {
      swallow = false;
      if (!ev.isPrimary || ev.button > 0 || ev.target.closest(".mui-f, .mui-r")) return;
      start = { x: ev.clientX, y: ev.clientY, t: ev.timeStamp, base: poseOf(v).x };
      // On the window, as a quick flick may leave the view before it is known
      // to be one. What is inside comes first, and takes what it wants.
      for (const [type, f] of watched) window.addEventListener(type, f, true);
      const r = el.getBoundingClientRect(), x = ev.clientX - r.left, y = ev.clientY - r.top;
      start.edges = v.swipe & 16 ? (x < 28 ? 2 : x > r.width - 28 ? 1 : 0) | (y < 28 ? 8 : y > r.height - 28 ? 4 : 0) : 15;
      if (v.state & DRAGGABLE) {
        start.grip = v.touch?.handle > 0 && x > r.width - v.touch.handle;
        start.lift = start.grip || ev.pointerType === "mouse"; // as soon as it moves
        if (!start.lift) held = setTimeout(() => lift(ev), 350);
      } else if (v.state & LONG_PRESS) {
        held = setTimeout(() => {
          start = null;
          swallow = true;
          if (v.slot >= 0) send(GESTURE, v.slot, 1);
        }, 500);
      }
    });
    // blocked reports whether something in the view wants to scroll that way.
    const blocked = (target, dir) => {
      for (let e = target; e && e !== el; e = e.parentElement) {
        if (dir === DOWNWARD && e.scrollTop > 0) return true;
        if (dir === UPWARD && e.scrollTop < e.scrollHeight - e.clientHeight - 1) return true;
        if (dir === RIGHTWARD && e.scrollLeft > 0) return true;
        if (dir === LEFTWARD && e.scrollLeft < e.scrollWidth - e.clientWidth - 1) return true;
      }
      return false;
    };
    const reveals = () => v.touch && (v.touch.right > 0 || v.touch.left > 0);
    // offset returns how far the swipe has taken the view.
    const offset = (ev) => {
      const dx = ev.clientX - start.x, dy = ev.clientY - start.y;
      if (reveals()) {
        const w = el.clientWidth, p = start.base + dx;
        return [(start.side < 0 ? Math.min(Math.max(p, -w), 0) : Math.max(Math.min(p, w), 0)) - start.base, 0];
      }
      return start.dir & 3 ? [start.dir === RIGHTWARD ? Math.max(dx, 0) : Math.min(dx, 0), 0]
        : [0, start.dir === DOWNWARD ? Math.max(dy, 0) : Math.min(dy, 0)];
    };
    const move = (ev) => {
      if (mine_) {
        last = { x: ev.clientX, y: ev.clientY };
        follow();
        report(2);
        ev.taken = true;
        return;
      }
      if (ev.taken) { clearTimeout(held); start = null; }
      if (!start) return;
      const dx = ev.clientX - start.x, dy = ev.clientY - start.y;
      if (!swiping) {
        if (Math.hypot(dx, dy) < (start.lift ? 4 : 8)) return;
        clearTimeout(held);
        if (start.lift) { lift(ev); ev.taken = true; return; }
        const dir = Math.abs(dx) > Math.abs(dy) ? (dx > 0 ? RIGHTWARD : LEFTWARD) : (dy > 0 ? DOWNWARD : UPWARD);
        // One that is aside can also be swiped back.
        const back = reveals() ? (start.base < 0 ? RIGHTWARD : start.base > 0 ? LEFTWARD : 0) : 0;
        if (!((v.swipe & start.edges | back) & dir) || blocked(ev.target, dir)) { start = null; return; }
        swiping = swallow = true;
        start.dir = dir;
        el.setPointerCapture(ev.pointerId);
        el.classList.add("mui-moving");
        el.style.transition = "none";
        if (reveals()) {
          start.side = Math.sign(start.base) || (dir === RIGHTWARD ? 1 : -1);
          if (!start.base) send(PULL, v.slot, start.side < 0 ? 1 : 2);
        }
      }
      const [x, y] = offset(ev);
      el.style.transform = transform(v, px(x), px(y));
      if (reveals()) {
        const armed = Math.abs(start.base + x) > el.clientWidth * 0.55;
        if (armed !== !!start.armed) {
          start.armed = armed;
          buzz();
          send(PULL, v.slot, armed ? 3 : 4);
        }
      }
      ev.taken = true;
    };
    const end = (ev) => {
      for (const [type, f] of watched) window.removeEventListener(type, f, true);
      clearTimeout(held);
      const up = ev.type === "pointerup";
      if (mine_) {
        last = { x: ev.clientX || last.x, y: ev.clientY || last.y };
        drop(up ? 3 : 4);
        ev.taken = true;
      } else if (swiping) {
        const [x, y] = offset(ev), far = Math.abs(x || y), ms = Math.max(ev.timeStamp - start.t, 1);
        const size = start.dir & 3 ? el.clientWidth : el.clientHeight;
        const from = el.style.transform;
        if (v.slot < 0) {
          // it went while being swiped
        } else if (reveals()) {
          const p = Math.abs(start.base + x), fling = start.side * x / ms;
          const reach = start.side < 0 ? v.touch.left : v.touch.right;
          if (up && start.armed) send(GESTURE, v.slot, (start.side < 0 ? LEFTWARD : RIGHTWARD) << 1);
          else send(PULL, v.slot, up && (fling > 0.4 || (fling > -0.4 && p > reach / 2)) ? 5 : 6);
        } else if (up && (far > Math.min(size * 0.35, 160) || (far > 24 && far / ms > 0.5))) {
          send(GESTURE, v.slot, start.dir << 1);
        }
        if (v.slot >= 0) { // not gone as a result: to where it belongs it goes
          el.style.transform = transform(v);
          if (v.motion) setMotion(v); else el.style.transition = "";
          el.animate([{ transform: from }, { transform: transform(v) || "none" }], { duration: 220, easing: curves[0] });
        }
        ev.taken = true;
      }
      start = null;
      swiping = false;
      el.classList.remove("mui-moving");
    };
    const watched = [["pointermove", move], ["pointerup", end], ["pointercancel", end]];
  }

  // Lets the user look closer at a picture, by any means a browser has. Nothing
  // of that involves Go. Until the picture is zoomed, drags are left to what it
  // is in.
  function zoomable(v) {
    const el = v.el, img = v.image;
    const down = new Map(); // the pointers on it, by id
    let zoom = 1, x = 0, y = 0; // the picture is moved by (x, y), then scaled
    let last = null;   // the middle of the pointers, and how far apart they are
    let moved = false; // it is no tap
    let flying = 0;    // the frame in which it moves on by itself
    let speed = [0, 0], when = 0;
    let tap = 0;       // timer: was it one tap, or the first of two?

    // within keeps the picture in the view, in the middle where there is room
    // to spare. gap is what it leaves free at each side when not zoomed.
    const within = (at, room, gap) => {
      const size = (room - 2 * gap) * zoom;
      return size <= room ? (room - size) / 2 - gap * zoom : Math.min(Math.max(at, room - size - gap * zoom), -gap * zoom);
    };
    const show = (ms = 0) => {
      const w = el.clientWidth, h = el.clientHeight, iw = img.naturalWidth, ih = img.naturalHeight;
      const k = iw && ih ? Math.min(w / iw, h / ih) : 0;
      x = within(x, w, k ? (w - iw * k) / 2 : 0);
      y = within(y, h, k ? (h - ih * k) / 2 : 0);
      img.style.transition = ms && !calm.matches ? `transform ${ms}ms ${curves[0]}` : "none";
      img.style.transform = zoom === 1 ? "" : `translate(${x}px, ${y}px) scale(${zoom})`;
      el.classList.toggle("in", zoom > 1.01);
    };
    // zoomTo zooms, keeping what is at (cx, cy), in the window, there.
    const zoomTo = (z, cx, cy, ms) => {
      const r = el.getBoundingClientRect(), px = cx - r.left, py = cy - r.top;
      // Far enough for each of its pixels to be seen.
      const most = Math.max(4, 2 * img.naturalWidth / (el.clientWidth * devicePixelRatio || 1));
      z = Math.min(Math.max(z, 1), most);
      x = px - (px - x) * z / zoom;
      y = py - (py - y) * z / zoom;
      zoom = z;
      show(ms);
    };
    const toggle = (cx, cy) => zoomTo(zoom > 1.01 ? 1 : 2.5, cx, cy, 250);
    const middle = () => {
      const r = el.getBoundingClientRect();
      return [r.left + r.width / 2, r.top + r.height / 2];
    };
    const reset = () => { cancelAnimationFrame(flying); zoom = 1; x = y = 0; show(); };
    img.addEventListener("load", reset);
    v.reset = reset;

    const act = (cx, cy, touch) => {
      const o = root.getBoundingClientRect();
      if (v.slot >= 0) send(ACTION, v.slot, cx - o.left, cy - o.top, touch ? 1 : 0);
    };
    el.addEventListener("click", (ev) => {
      if (moved) return;
      if (tap) {
        clearTimeout(tap);
        tap = 0;
        toggle(ev.clientX, ev.clientY);
        return;
      }
      tap = setTimeout(() => { tap = 0; act(ev.clientX, ev.clientY, ev.pointerType === "touch"); }, 280);
    });
    el.addEventListener("keydown", (ev) => {
      if (ev.key === "Enter" || ev.key === " ") act(...middle());
      else if (ev.key === "+" || ev.key === "=") zoomTo(zoom * 1.5, ...middle(), 150);
      else if (ev.key === "-") zoomTo(zoom / 1.5, ...middle(), 150);
      else if (ev.key === "0") zoomTo(1, ...middle(), 150);
      else if (zoom > 1.01 && ev.key.startsWith("Arrow")) {
        x += { ArrowLeft: 60, ArrowRight: -60 }[ev.key] || 0;
        y += { ArrowUp: 60, ArrowDown: -60 }[ev.key] || 0;
        show(100);
      } else return;
      ev.preventDefault();
    });
    // The wheel zooms with Ctrl held, which is also what pinching a trackpad
    // looks like. Otherwise it moves a zoomed picture, or is not for this.
    el.addEventListener("wheel", (ev) => {
      const line = ev.deltaMode === 1 ? 16 : 1;
      cancelAnimationFrame(flying);
      if (ev.ctrlKey || ev.metaKey) {
        const by = Math.min(Math.max(ev.deltaY * line, -50), 50);
        zoomTo(zoom * Math.exp(-by / 100), ev.clientX, ev.clientY);
      } else if (zoom > 1.01) {
        x -= ev.deltaX * line;
        y -= ev.deltaY * line;
        show();
      } else return;
      ev.preventDefault();
    }, { passive: false });
    // Safari has events of its own for pinching a trackpad. On a phone it sends
    // them too, along with the pointers'.
    let from = 1;
    el.addEventListener("gesturestart", (ev) => { ev.preventDefault(); from = zoom; });
    el.addEventListener("gesturechange", (ev) => {
      ev.preventDefault();
      if (!down.size) zoomTo(from * ev.scale, ev.clientX, ev.clientY);
    });
    // Two fingers are never for scrolling the page.
    el.addEventListener("touchstart", (ev) => { if (ev.touches.length > 1) ev.preventDefault(); }, { passive: false });

    const measure = () => {
      const p = [...down.values()];
      const mx = p.reduce((s, q) => s + q.x, 0) / p.length, my = p.reduce((s, q) => s + q.y, 0) / p.length;
      return { x: mx, y: my, apart: p.length > 1 ? Math.hypot(p[0].x - p[1].x, p[0].y - p[1].y) : 0 };
    };
    el.addEventListener("pointerdown", (ev) => {
      if (ev.button > 0 || down.size > 1) return;
      cancelAnimationFrame(flying);
      if (!down.size) {
        moved = false;
        start = { x: ev.clientX, y: ev.clientY };
        // Before what it is in hears of them, which may want to be swiped.
        for (const [type, f] of watched) window.addEventListener(type, f, true);
      }
      down.set(ev.pointerId, { x: ev.clientX, y: ev.clientY });
      last = measure();
      speed = [0, 0];
      when = ev.timeStamp;
    });
    let start = null;
    const move = (ev) => {
      if (!down.has(ev.pointerId)) return;
      down.set(ev.pointerId, { x: ev.clientX, y: ev.clientY });
      if (Math.hypot(ev.clientX - start.x, ev.clientY - start.y) > 6 || down.size > 1) moved = true;
      // What it is in is being swiped, or may yet be.
      if (el.closest(".mui-moving") || (zoom <= 1.01 && down.size < 2)) { last = measure(); return; }
      ev.taken = true;
      if (!moved) return;
      const now = measure(), dx = now.x - last.x, dy = now.y - last.y;
      const ms = Math.max(ev.timeStamp - when, 1);
      speed = [0.7 * dx / ms + 0.3 * speed[0], 0.7 * dy / ms + 0.3 * speed[1]];
      when = ev.timeStamp;
      x += dx;
      y += dy;
      if (last.apart && now.apart) zoomTo(zoom * now.apart / last.apart, now.x, now.y);
      else show();
      last = now;
    };
    const end = (ev) => {
      if (!down.delete(ev.pointerId)) return;
      // Almost whole is whole: it could not be told, yet takes drags.
      if (down.size === 1 && zoom > 1 && zoom < 1.1) zoomTo(1, ...middle(), 150);
      if (down.size) { last = measure(); speed = [0, 0]; return; }
      for (const [type, f] of watched) window.removeEventListener(type, f, true);
      if (ev.type !== "pointerup" || !moved || zoom <= 1.01 || calm.matches || ev.timeStamp - when > 60) return;
      // On it glides, slowing down.
      let t = performance.now();
      const glide = (now) => {
        const ms = now - t;
        t = now;
        x += speed[0] * ms;
        y += speed[1] * ms;
        const slow = Math.exp(-ms / 160);
        speed = [speed[0] * slow, speed[1] * slow];
        show();
        if (Math.hypot(...speed) > 0.02) flying = requestAnimationFrame(glide);
      };
      flying = requestAnimationFrame(glide);
    };
    const watched = [["pointermove", move], ["pointerup", end], ["pointercancel", end]];
  }

  // ---- batches ------------------------------------------------------------

  function apply(bytes, length) {
    const dv = new DataView(bytes.buffer, bytes.byteOffset, length);
    let p = 0;
    const u32 = () => { const v = dv.getUint32(p, true); p += 4; return v; };
    const i32 = () => { const v = dv.getInt32(p, true); p += 4; return v; };
    const str = () => {
      const n = u32(), s = utf8.decode(new Uint8Array(dv.buffer, dv.byteOffset + p, n));
      p += (n + 3) & ~3;
      return s;
    };
    const color = () => {
      const c = u32(), a = c >>> 24;
      const rgb = `${(c >> 16) & 255},${(c >> 8) & 255},${c & 255}`;
      return a === 255 ? `rgb(${rgb})` : `rgba(${rgb},${a / 255})`;
    };
    const f32 = () => { const v = dv.getFloat32(p, true); p += 4; return v; };
    const entering = [];
    while (p < length) {
      const w = u32(), slot = w >>> 8;
      switch (w & 255) {
        case 1: { // create
          const k = u32(), v = create(slot, k & 255);
          views[slot] = v;
          v.parent = views[k >>> 8].body;
          v.parent.append(v.el);
          if (v.kind === VIEW) entering.push(v);
          break;
        }
        case 6: // forget
          views[slot].slot = -1;
          views[slot] = undefined;
          break;
        case 7: // exit
          views[slot].slot = -1;
          exit(views[slot], u32());
          views[slot] = undefined;
          break;
        case 2: // remove
          views[slot].slot = -1; // first: removing it can blur it
          views[slot].el.remove();
          views[slot] = undefined;
          break;
        case 3: { // move
          const before = u32(), v = views[slot];
          // moveBefore keeps the focus and scroll offset of what it moves.
          const how = v.parent.moveBefore ? "moveBefore" : "insertBefore";
          v.parent[how](v.el, before ? views[before].el : null);
          break;
        }
        case 4: props(views[slot], u32()); break;
        case 5: { // background
          const c = dv.getUint32(p, true);
          root.style.background = color();
          // Have the browser's own widgets and scrollbars match it.
          const light = ((c >> 16) & 255) * 3 + ((c >> 8) & 255) * 6 + (c & 255);
          root.style.colorScheme = light > 1275 ? "light" : "dark";
          break;
        }
        default: throw new Error("microui: bad batch");
      }
    }
    for (const v of entering) if (v.slot >= 0) enter(v);
    lifted?.follow(); // what is being dragged stays under the finger
    if (focusOn) focusOn.el.focus();
    else if (focusOff) focusOff.el.blur();
    focusOn = focusOff = null;

    function props(v, m) {
      const s = v.el.style;
      if (m & 1) {
        const x = i32(), y = i32(), w = i32(), h = i32();
        s.left = px(x); s.top = px(y); s.width = px(w); s.height = px(h);
        if (v.kind === ZOOM_IN && (v.w !== w || v.h !== h)) { v.w = w; v.h = h; v.reset(); }
        if (v.kind === TEXT) s.lineHeight = px(h);
        if (v.kind === SCROLLER) { v.width = w; overflow(v); }
      }
      if (m & 2) {
        const l = i32(), t = i32(), r = i32(), b = i32();
        s.clipPath = l | t | r | b ? `inset(${t}px ${r}px ${b}px ${l}px)` : "";
      }
      if (m & 4) {
        const s = str();
        if (v.kind === BUTTON) { v.label.textContent = s; v.label.hidden = !s; }
        else if (isField(v)) setValue(v.el, s);
        else v.el.textContent = s;
      }
      if (m & 8) {
        v.font = fonts[u32()];
        if (v.kind === TEXT) {
          // "font" resets line-height, so put that back
          const lh = s.lineHeight;
          s.font = v.font.css;
          s.lineHeight = lh;
        } else if (v.themed !== false) s.font = v.font.css;
      }
      if (m & 16) {
        const c = color();
        if (v.kind === BOX) s.background = c;
        else if (v.kind === BUTTON || isField(v)) s.setProperty("--ink", c);
        else s.color = c;
      }
      if (m & 32 && v.kind === VIEW) {
        s.backgroundColor = color();
        p += 8; // how it looks hovered and pressed, which is its own affair
        const c = color();
        s.outline = c.endsWith(",0)") ? "" : `1px solid ${c}`;
        s.outlineOffset = "-1px";
      } else if (m & 32) {
        s.setProperty("--fill", color());
        s.setProperty("--hover", color());
        s.setProperty("--press", color());
        const c = color();
        s.setProperty("--border", c);
        v.bordered = !c.endsWith(",0)");
        shape(v);
      }
      if (m & 64) { v.radius = u32(); shape(v); }
      let state = v.state;
      if (m & 128) state = u32();
      if (m & 256) {
        const ic = icons[u32()];
        v.path.setAttribute("d", ic ? ic.d : "");
        v.path.setAttribute("fill", ic && ic.solid ? "currentColor" : "none");
      }
      if (m & 512) {
        v.content = i32();
        v.body.style.width = px(v.content); v.body.style.height = px(i32());
        overflow(v);
      }
      if (m & 1024) {
        const x = i32(), y = i32();
        if (v.el.scrollLeft !== x) v.el.scrollLeft = x;
        if (v.el.scrollTop !== y) v.el.scrollTop = y;
      }
      if (m & 2048) { v.pad = i32(); if (isField(v)) shape(v); }
      if (m & 4096) {
        const s = str();
        if (v.kind === IMAGE) v.el.alt = s;
        else if (v.kind === ZOOM_IN) v.image.alt = s;
        else if (v.kind !== VIEW) v.el.placeholder = s;
        else if (s) v.el.setAttribute("aria-label", s);
        else v.el.removeAttribute("aria-label");
      }
      if (m & 8192) {
        if (v.kind === VIEW) v.role = u32(); else setTraits(v, u32());
      }
      if (m & 16384) { s.setProperty("--accent", color()); s.setProperty("--select", color()); }
      if (m & 32768) { const n = u32(); s.boxShadow = n ? `0 ${n / 3}px ${n}px rgba(0, 0, 0, .35)` : ""; }
      if (m & 65536) { v.pose = { alpha: f32(), scale: f32(), turn: f32(), x: i32(), y: i32() }; setPose(v); }
      if (m & 131072) {
        const w = u32();
        v.motion = { enter: w & 255, exit: (w >> 8) & 255, curve: (w >> 16) & 255, change: w >>> 24, ms: u32() };
        if (calm.matches) v.motion.ms = Math.min(v.motion.ms, 150);
        // Not while this batch is still setting it up.
        if (entering.includes(v)) requestAnimationFrame(() => setMotion(v)); else setMotion(v);
      }
      if (m & 262144) {
        const id = u32(), fit = u32(), url = str();
        const img = v.image || v.el;
        if (!v.image) img.style.objectFit = ["cover", "contain", "fill"][fit];
        img.src = url || images[id];
      }
      if (m & 524288) { const x = f32(); if (+v.el.value !== x) v.el.value = x; }
      if (m & 1048576) v.touch = { right: u32(), left: u32(), handle: u32() };
      if (m & 128 && v.kind === SLIDER) v.el.disabled = !!(state & DISABLED);
      if (m & 128 && v.kind === GROUP) v.el.inert = !!(state & INERT);
      if (m & (128 | 8192) && v.kind === VIEW) setView(v, state);
      if (m & (8 | 64 | 128 | 2048)) {
        v.state = state;
        if (v.kind === BUTTON) setState(v, state);
        else if (isField(v)) setField(v, state);
      }
      if (m & 128 && isField(v) && v.kind !== DATE) {
        // Only when Go says so: it is not told again what it did not change.
        const active = document.activeElement === v.el;
        if (state & FOCUSED && !active) focusOn = v;
        if (!(state & FOCUSED) && active) focusOff = v;
      }
    }
  }

  // ---- events -------------------------------------------------------------

  let covered = 0;

  function viewport() {
    // Not constant: plugging a mouse into a Mac can change it.
    send(SCROLLBAR, 0, barProbe.offsetWidth - barProbe.clientWidth);
    const p = getComputedStyle(probe), n = (s) => parseFloat(s) || 0;
    // A phone's keyboard covers the page rather than resizing it.
    const vv = window.visualViewport;
    const keyboard = vv && vv.scale === 1 ? Math.max(window.innerHeight - vv.height - vv.offsetTop, 0) : 0;
    send(VIEWPORT, 0, root.clientWidth, root.clientHeight,
      n(p.paddingTop), n(p.paddingRight), n(p.paddingBottom), n(p.paddingLeft));
    if (keyboard !== covered) {
      covered = keyboard;
      send(KEYBOARD, 0, keyboard);
      // Once the layout has made room for it, show what is being typed in.
      if (keyboard) requestAnimationFrame(() => requestAnimationFrame(() => {
        const f = document.activeElement;
        if (f?.classList.contains("mui-f")) f.scrollIntoView({ block: "nearest" });
      }));
    }
  }

  function listen(fn) {
    emit = fn;
    const on = (target, types, f) => {
      for (const t of types.split(" ")) target.addEventListener(t, f, { signal: off.signal, passive: true });
    };
    const pointer = (kind) => (ev) => {
      if (!ev.isPrimary || ev.taken || (kind !== MOVE && ev.button > 0)) return;
      // Native buttons and fields handle presses themselves.
      if (kind === DOWN && ev.target.closest?.(".mui-b, .mui-f, .mui-p, .mui-r, .mui-z")) return;
      const o = root.getBoundingClientRect();
      send(kind, 0, ev.clientX - o.left, ev.clientY - o.top, ev.pointerType === "touch" ? 1 : 0);
    };
    on(root, "pointerdown", pointer(DOWN));
    // A browser takes the focus from a field as soon as anything else is
    // pressed. Here a button leaves it be, so that the keyboard stays up, and
    // the app has its say about a press on nothing.
    root.addEventListener("mousedown", (ev) => {
      if (document.activeElement?.classList.contains("mui-f") && !ev.target.closest(".mui-f, .mui-r")) ev.preventDefault();
    }, { signal: off.signal });
    on(root, "click", (ev) => {
      if (document.activeElement?.classList.contains("mui-f") && !ev.target.closest(".mui-b, .mui-f, .mui-p, .mui-r")) send(DISMISS, 0);
    });
    on(window, "keydown", (ev) => { if (ev.key === "Escape") send(BACK, 0); });
    on(window, "popstate", () => send(URL_IS, 0, 0, 0, 0, 0, 0, 0, address()));
    if (address() !== "/") send(URL_IS, 0, 0, 0, 0, 0, 0, 0, address());
    on(window, "pointermove", pointer(MOVE));
    on(window, "pointerup pointercancel", pointer(UP));
    new ResizeObserver(viewport).observe(root);
    if (window.visualViewport) on(window.visualViewport, "resize scroll", viewport);
    darkColors.addEventListener("change", appearance, { signal: off.signal });
    appearance();
    viewport();
  }

  function stop() { off.abort(); emit = () => {}; }

  return { registerFont, setURL, defineFont, textWidth, defineIcon, defineImage, setClipboard, apply, listen, stop };
};
