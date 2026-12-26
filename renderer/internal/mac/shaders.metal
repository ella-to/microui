// The same as the shaders of internal/gpu/shaders, in Metal's language.
#include <metal_stdlib>
using namespace metal;

struct Quad { float4 a0, a1, clip, color, uv, shape; };

struct QuadPoint {
  float4 at [[position]];
  float2 p;
  float2 pos;
  float4 clip [[flat]];
  float4 color [[flat]];
  float4 uv [[flat]];
  float4 shape [[flat]];
  float3 size [[flat]];
};

vertex QuadPoint quadVertex(uint id [[vertex_id]], uint n [[instance_id]], const device Quad *quads [[buffer(0)]],
                            constant float4 &target [[buffer(1)]]) {
  Quad q = quads[n];
  QuadPoint o;
  float2 wh = q.a1.zw;
  float pad = q.shape.w == 2.0f ? q.shape.z * 1.5f : 1.0f;
  float2 corner = float2(float(id & 1), float(id >> 1));
  o.p = mix(float2(-pad), wh + pad, corner);
  o.pos = q.a0.xy + q.a0.zw * (o.p.x / wh.x) + q.a1.xy * (o.p.y / wh.y);
  o.clip = q.clip; o.color = q.color; o.uv = q.uv; o.shape = q.shape;
  o.size = float3(wh, length(q.a0.zw) / wh.x);
  float2 c = o.pos / target.xy * 2.0f - 1.0f;
  o.at = float4(c.x, -c.y, 0.0f, 1.0f);
  return o;
}

static float coverage(float2 p, float2 wh, float r) {
  if (wh.x <= 0.0f || wh.y <= 0.0f) return 0.0f;
  if (r <= 0.0f) {
    float2 c = clamp(min(p + 0.5f, wh) - max(p - 0.5f, 0.0f), 0.0f, 1.0f);
    return c.x * c.y;
  }
  r = min(r, min(wh.x, wh.y) / 2.0f);
  float2 q = abs(p - wh / 2.0f) - (wh / 2.0f - r);
  return clamp(0.5f - (min(max(q.x, q.y), 0.0f) + length(max(q, 0.0f)) - r), 0.0f, 1.0f);
}

static float2 erf2(float2 x) {
  float2 s = sign(x), a = abs(x);
  float2 d = 1.0f + (0.278393f + (0.230389f + 0.078108f * (a * a)) * a) * a;
  d *= d;
  return s - s / (d * d);
}

static float shadow(float2 p, float4 shape, float4 uv, float2 size) {
  float2 h = size / 2.0f, c = p - h;
  float sigma = max(shape.z / 2.0f, 0.5f), r = min(shape.x, min(h.x, h.y));
  float low = c.y - h.y, high = c.y + h.y;
  float from = clamp(-3.0f * sigma, low, high), to = clamp(3.0f * sigma, low, high);
  float stride = (to - from) / 4.0f, y = from + stride / 2.0f, v = 0.0f;
  for (int i = 0; i < 4; i++) {
    float delta = min(h.y - r - abs(c.y - y), 0.0f);
    float curved = h.x - r + sqrt(max(0.0f, r * r - delta * delta));
    float2 e = 0.5f * erf2((c.x + float2(curved, -curved)) * (0.70710678f / sigma));
    v += (e.x - e.y) * exp(-y * y / (2.0f * sigma * sigma)) / (2.5066283f * sigma) * stride;
    y += stride;
  }
  return v * (1.0f - coverage(p - uv.xy, size, shape.x));
}

fragment float4 quadFragment(QuadPoint o [[stage_in]], texture2d<float> tex [[texture(0)]], sampler smooth [[sampler(0)]]) {
  if (o.pos.x < o.clip.x || o.pos.x > o.clip.z || o.pos.y < o.clip.y || o.pos.y > o.clip.w) discard_fragment();
  float4 t = tex.sample(smooth, mix(o.uv.xy, o.uv.zw, o.p / o.size.xy), level(0.0f));
  float c, k = o.size.z;
  if (o.shape.w == 2.0f) {
    c = shadow(o.p, o.shape, o.uv, o.size.xy);
  } else {
    c = coverage(o.p * k, o.size.xy * k, o.shape.x * k);
    if (o.shape.y > 0.0f) {
      float b = o.shape.y * k;
      c -= coverage(o.p * k - b, o.size.xy * k - 2.0f * b, max(o.shape.x * k - b, 0.0f));
    }
  }
  float4 color = o.color * c;
  if (o.shape.w == 1.0f) color *= t;
  return color;
}

struct Vertex { packed_float3 position; packed_float3 normal; packed_float4 color; };
struct Place { float4x4 view; float4x4 world; };

struct MeshPoint {
  float4 at [[position]];
  float3 facing;
  float4 color;
};

vertex MeshPoint meshVertex(uint id [[vertex_id]], const device Vertex *vertices [[buffer(0)]], constant Place &place [[buffer(1)]]) {
  Vertex v = vertices[id];
  MeshPoint o;
  o.facing = (place.world * float4(float3(v.normal), 0.0f)).xyz;
  o.color = float4(v.color);
  o.at = place.view * float4(float3(v.position), 1.0f);
  return o;
}

fragment float4 meshFragment(MeshPoint o [[stage_in]]) {
  float lit = 0.35f + 0.65f * max(dot(normalize(o.facing), float3(0.37139067f, 0.7427813f, 0.55708601f)), 0.0f);
  return float4(o.color.rgb * lit * o.color.a, o.color.a);
}
