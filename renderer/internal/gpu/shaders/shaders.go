// Package shaders holds the programs that draw Quads and Meshes with OpenGL
// and Vulkan. Direct3D and Metal have languages of their own: see the files
// of internal/win and internal/mac.
//
// There is one source for both. OpenGL compiles it as the program runs.
// Vulkan takes it compiled, to the .spv files here. After changing a shader:
//
//	go generate ./renderer/internal/gpu/shaders
//
// which needs glslangValidator.
package shaders

import _ "embed"

//go:generate ./compile.sh

var (
	//go:embed quad.vert
	QuadVert string
	//go:embed quad.frag
	QuadFrag string
	//go:embed mesh.vert
	MeshVert string
	//go:embed mesh.frag
	MeshFrag string

	//go:embed quad.vert.spv
	QuadVertSPV []byte
	//go:embed quad.frag.spv
	QuadFragSPV []byte
	//go:embed mesh.vert.spv
	MeshVertSPV []byte
	//go:embed mesh.frag.spv
	MeshFragSPV []byte
)
