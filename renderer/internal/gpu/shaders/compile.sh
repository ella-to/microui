#!/bin/sh
# Compiles the shaders for Vulkan. See shaders.go.
set -e
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for f in quad.vert quad.frag mesh.vert mesh.frag; do
  {
    echo '#version 450'
    echo '#define VARY(n) layout(location = n)'
    case $f in
    quad.vert)
      echo '#define VERTEX gl_VertexIndex'
      # Vulkan has y point down, which is what a z of -1 does.
      echo 'layout(push_constant) uniform Push { vec4 target; };' ;;
    quad.frag) echo 'layout(set = 0, binding = 0) uniform sampler2D tex;' ;;
    mesh.vert)
      echo '#define PLACE(p) vec4(p.x, -p.y, p.z, p.w)'
      echo 'layout(push_constant) uniform Push { mat4 view; mat4 world; };' ;;
    esac
    cat "$f"
  } > "$tmp/$f"
  glslangValidator -V --target-env vulkan1.0 -o "$f.spv" "$tmp/$f" > "$tmp/log" || { cat "$tmp/log"; exit 1; }
done
