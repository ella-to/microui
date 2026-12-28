// Places a gpu.Quad. The code in software.go does the same.
layout(location = 0) in vec4 a0;     // x y ux uy
layout(location = 1) in vec4 a1;     // vx vy w h
layout(location = 2) in vec4 a2;     // clip
layout(location = 3) in vec4 a3;     // color
layout(location = 4) in vec4 a4;     // uv
layout(location = 5) in vec4 a5;     // radius border blur kind
VARY(0) out vec2 at;                 // in the quad, from its top left corner
VARY(1) out vec2 pos;                // in the target
VARY(2) flat out vec4 clip;
VARY(3) flat out vec4 color;
VARY(4) flat out vec4 uv;
VARY(5) flat out vec4 shape;
VARY(6) flat out vec3 size;          // w h, pixels per unit

void main() {
  vec2 wh = a1.zw;
  float pad = a5.w == 2.0 ? a5.z * 1.5 : 1.0;
  vec2 corner = vec2(float(VERTEX & 1), float(VERTEX >> 1));
  at = mix(vec2(-pad), wh + pad, corner);
  pos = a0.xy + a0.zw * (at.x / wh.x) + a1.xy * (at.y / wh.y);
  clip = a2; color = a3; uv = a4; shape = a5;
  size = vec3(wh, length(a0.zw) / wh.x);
  vec2 p = pos / target.xy * 2.0 - 1.0;
  gl_Position = vec4(p.x, -p.y * target.z, 0.0, 1.0);
}
