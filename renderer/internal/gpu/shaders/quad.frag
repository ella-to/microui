// Draws a gpu.Quad. The code in software.go does the same.
VARY(0) in vec2 at;
VARY(1) in vec2 pos;
VARY(2) flat in vec4 clip;
VARY(3) flat in vec4 color;
VARY(4) flat in vec4 uv;
VARY(5) flat in vec4 shape;
VARY(6) flat in vec3 size;
layout(location = 0) out vec4 result;

float coverage(vec2 p, vec2 wh, float r) {
  if (wh.x <= 0.0 || wh.y <= 0.0) return 0.0;
  if (r <= 0.0) {
    vec2 c = clamp(min(p + 0.5, wh) - max(p - 0.5, 0.0), 0.0, 1.0);
    return c.x * c.y;
  }
  r = min(r, min(wh.x, wh.y) / 2.0);
  vec2 q = abs(p - wh / 2.0) - (wh / 2.0 - r);
  return clamp(0.5 - (min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - r), 0.0, 1.0);
}

vec2 erf2(vec2 x) {
  vec2 s = sign(x), a = abs(x);
  vec2 d = 1.0 + (0.278393 + (0.230389 + 0.078108 * (a * a)) * a) * a;
  d *= d;
  return s - s / (d * d);
}

float shadow(vec2 p) {
  vec2 h = size.xy / 2.0, c = p - h;
  float sigma = max(shape.z / 2.0, 0.5), r = min(shape.x, min(h.x, h.y));
  float low = c.y - h.y, high = c.y + h.y;
  float from = clamp(-3.0 * sigma, low, high), to = clamp(3.0 * sigma, low, high);
  float stride = (to - from) / 4.0, y = from + stride / 2.0, v = 0.0;
  for (int i = 0; i < 4; i++) {
    float delta = min(h.y - r - abs(c.y - y), 0.0);
    float curved = h.x - r + sqrt(max(0.0, r * r - delta * delta));
    vec2 e = 0.5 * erf2((c.x + vec2(curved, -curved)) * (0.70710678 / sigma));
    v += (e.x - e.y) * exp(-y * y / (2.0 * sigma * sigma)) / (2.5066283 * sigma) * stride;
    y += stride;
  }
  return v * (1.0 - coverage(p - uv.xy, size.xy, shape.x));
}

void main() {
  if (pos.x < clip.x || pos.x > clip.z || pos.y < clip.y || pos.y > clip.w) discard;
  // Outside of any branch, as what a texture shows may depend on its neighbors.
  vec4 t = texture(tex, mix(uv.xy, uv.zw, at / size.xy));
  float c, k = size.z;
  if (shape.w == 2.0) {
    c = shadow(at);
  } else {
    c = coverage(at * k, size.xy * k, shape.x * k);
    if (shape.y > 0.0) {
      float b = shape.y * k;
      c -= coverage(at * k - b, size.xy * k - 2.0 * b, max(shape.x * k - b, 0.0));
    }
  }
  result = color * c;
  if (shape.w == 1.0) result *= t;
}
