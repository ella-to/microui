// Places a gpu.Vertex.
layout(location = 0) in vec3 position;
layout(location = 1) in vec3 normal;
layout(location = 2) in vec4 ink;
VARY(0) out vec3 facing;
VARY(1) out vec4 color;

void main() {
  facing = (world * vec4(normal, 0.0)).xyz;
  color = ink;
  vec4 p = view * vec4(position, 1.0);
  gl_Position = PLACE(p);
}
