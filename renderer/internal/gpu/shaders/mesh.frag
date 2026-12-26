// Lights a gpu.Mesh: see gpu.Light.
VARY(0) in vec3 facing;
VARY(1) in vec4 color;
layout(location = 0) out vec4 result;

void main() {
  float lit = 0.35 + 0.65 * max(dot(normalize(facing), vec3(0.37139067, 0.7427813, 0.55708601)), 0.0);
  result = vec4(color.rgb * lit * color.a, color.a);
}
