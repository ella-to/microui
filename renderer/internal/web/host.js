// The browser side of the native renderer: owns the DOM elements and applies
// the batches that package scene encodes. See scene.go for the wire format and
// host.go for the event kinds; the numbers here must match.
globalThis.microuiHost = function () {
  "use strict";

  const VIEWPORT = 2, ACTION = 3, SCROLL = 4, MOVE = 5, DOWN = 6, UP = 7, SCROLLBAR = 8,
    EDIT = 9, FOCUS = 10;
  const CLIP = 2, SCROLLER = 3, BUTTON = 4, BOX = 5, TEXT = 6, ICON = 7,
    FIELD = 8, AREA = 9;
  const LOADING = 1, DISABLED = 2, PLATFORM = 4, CENTER = 8, RIGHT = 16, FOCUSED = 32;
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
.mui-f { display: block; resize: none; -webkit-user-select: text; user-select: text; }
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

  function textWidth(id, s) {
    measure.font = fonts[id].css;
    return measure.measureText(s).width;
  }

  // ---- views --------------------------------------------------------------

  const SVG = "http://www.w3.org/2000/svg";
  // Icons are drawn in a 24 by 24 box.
  const icons = {
    1: { d: "M7 7L17 17M17 7L7 17" },               // close
    2: { d: "M6 12.5L10.5 17L18 8" },               // check
    3: { d: "M9 6.5L16 12L9 17.5Z", solid: true },  // collapsed
    4: { d: "M6.5 9L17.5 9L12 16Z", solid: true },  // expanded
  };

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

  const isField = (v) => v.kind === FIELD || v.kind === AREA;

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
    f.style.padding = !themed ? "" : v.kind === AREA ? px(v.pad) : `0 ${v.pad}px`;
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
    if (document.activeElement === f) f.setSelectionRange(from, to, dir);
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
    while (p < length) {
      const w = u32(), slot = w >>> 8;
      switch (w & 255) {
        case 1: { // create
          const k = u32(), v = create(slot, k & 255);
          views[slot] = v;
          v.parent = views[k >>> 8].body;
          v.parent.append(v.el);
          break;
        }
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
    if (focusOn) focusOn.el.focus();
    else if (focusOff) focusOff.el.blur();
    focusOn = focusOff = null;

    function props(v, m) {
      const s = v.el.style;
      if (m & 1) {
        const x = i32(), y = i32(), w = i32(), h = i32();
        s.transform = "";
        s.left = px(x); s.top = px(y); s.width = px(w); s.height = px(h);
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
      if (m & 32) {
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
      if (m & 2048) v.pad = i32();
      if (m & 4096) v.el.placeholder = str();
      if (m & 8192) setTraits(v, u32());
      if (m & 16384) { s.setProperty("--accent", color()); s.setProperty("--select", color()); }
      if (m & (8 | 64 | 128 | 2048)) {
        v.state = state;
        if (v.kind === BUTTON) setState(v, state);
        else if (isField(v)) setField(v, state);
      }
      if (m & 128 && isField(v)) {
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
      n(p.paddingTop), n(p.paddingRight), Math.max(n(p.paddingBottom), keyboard), n(p.paddingLeft));
    if (keyboard !== covered) {
      covered = keyboard;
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
      if (!ev.isPrimary || (kind !== MOVE && ev.button > 0)) return;
      // Native buttons and fields handle presses themselves.
      if (kind === DOWN && ev.target.closest?.(".mui-b, .mui-f")) return;
      const o = root.getBoundingClientRect();
      send(kind, 0, ev.clientX - o.left, ev.clientY - o.top, ev.pointerType === "touch" ? 1 : 0);
    };
    on(root, "pointerdown", pointer(DOWN));
    on(window, "pointermove", pointer(MOVE));
    on(window, "pointerup pointercancel", pointer(UP));
    new ResizeObserver(viewport).observe(root);
    if (window.visualViewport) on(window.visualViewport, "resize scroll", viewport);
    viewport();
  }

  function stop() { off.abort(); emit = () => {}; }

  return { defineFont, textWidth, setClipboard, apply, listen, stop };
};
