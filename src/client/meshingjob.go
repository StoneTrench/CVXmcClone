package client

import (
	"fmt"
	"image/color"
	"unsafe"

	. "github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CVXmcClone/src/game/world"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"github.com/StoneTrench/CovarexEngine/engine/resources"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var FACE_INDICIES = [6][6]int32{
	{1, 2, 6, 6, 5, 1}, // back
	{3, 0, 4, 4, 7, 3}, // front
	{7, 4, 5, 5, 6, 7}, // top
	{0, 3, 2, 2, 1, 0}, // bottom
	{0, 1, 5, 5, 4, 0}, // left
	{2, 3, 7, 7, 6, 2}, // right
}
var VOXEL_VERTICES = [8]Vec3[float32]{
	InitVec3[float32](0, 0, 0), // 0
	InitVec3[float32](0, 0, 1), // 1
	InitVec3[float32](1, 0, 1), // 2
	InitVec3[float32](1, 0, 0), // 3
	InitVec3[float32](0, 1, 0), // 4
	InitVec3[float32](0, 1, 1), // 5
	InitVec3[float32](1, 1, 1), // 6
	InitVec3[float32](1, 1, 0), // 7
}
var VOXEL_UVS = [6]Vec2[float32]{
	InitVec2[float32](0, 1), // 0
	InitVec2[float32](1, 1), // 1
	InitVec2[float32](1, 0), // 2
	InitVec2[float32](1, 0), // 3
	InitVec2[float32](0, 0), // 4
	InitVec2[float32](0, 1), // 5
}
var COLOR_DIRECTION = [6]float32{
	0.9,
	0.9,
	1.0,
	0.7,
	0.8,
	0.8,
}

type MeshingJobResult struct {
	pos Vec3[int32]
	msh rl.Mesh
}

func shadeColor(c color.RGBA, factor float32) color.RGBA {
	r := float32(c.R) * factor
	g := float32(c.G) * factor
	b := float32(c.B) * factor
	if r > 255 {
		r = 255
	}
	if g > 255 {
		g = 255
	}
	if b > 255 {
		b = 255
	}
	c.R = uint8(r)
	c.G = uint8(g)
	c.B = uint8(b)
	return c
}

func meshChunk(level *world.Level, chunk_pos Vec3[int32], reg_blocks *resources.Registry[BlockType, BlockId]) (rl.Mesh, error) {
	var mesh rl.Mesh

	count_vertex := int32(0)
	count_triangle := int32(0)
	arr_vertices := []float32{}
	arr_color := []uint8{}
	arr_uvs := []float32{}

	chunk_world_pos := ChunkToWorld(chunk_pos)

	chunk := level.GetChunk(chunk_pos)
	if chunk == nil {
		return mesh, fmt.Errorf("no chunk returned")
	}

	for x := range int32(CHUNK_SIZE_X) {
		for y := range int32(CHUNK_SIZE_Y) {
			for z := range int32(CHUNK_SIZE_Z) {
				local_pos := InitVec3(x, y, z)

				block_id := chunk.Blocks[Vec3ToIndex(local_pos, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)]
				block_type, err := reg_blocks.GetById(block_id)
				if err != nil {
					return mesh, fmt.Errorf("failed to get block type for mesh: %w", err)
				}

				if block_type.IsSolid {
					for f := range 6 {
						neigh_array := NEIGHBOURS[f]
						face := FACE_INDICIES[f]

						can_draw_face := true

						neigh_pos := local_pos.Add(neigh_array).Add(chunk_world_pos)
						neigh_id, err := level.GetBlock(neigh_pos)
						if err == nil {
							neigh_type, err := reg_blocks.GetById(neigh_id)
							if err != nil {
								return mesh, fmt.Errorf("failed to get neighbour block type for mesh: %w", err)
							}
							can_draw_face = !neigh_type.IsSolid
						}

						if can_draw_face {
							face_color := shadeColor(rl.White, COLOR_DIRECTION[f])
							for v := range 6 {
								vert := VOXEL_VERTICES[face[v]]
								v_pos := CastVec3[float32](local_pos).Add(vert).Scale(OBJECT_VOXEL_SIZE)
								v_uv := VOXEL_UVS[v]

								arr_vertices = append(arr_vertices, v_pos.X, v_pos.Y, v_pos.Z)
								arr_color = append(arr_color, face_color.R, face_color.G, face_color.B, face_color.A)
								arr_uvs = append(arr_uvs, v_uv.X, v_uv.Y)
							}
							count_vertex += 6
							count_triangle += 2
						}
					}
				}
			}
		}
	}

	if count_vertex > 0 {
		mesh = rl.Mesh{
			VertexCount:   count_vertex,
			TriangleCount: count_triangle,
			Vertices:      unsafe.SliceData(arr_vertices),
			Colors:        unsafe.SliceData(arr_color),
			Texcoords:     unsafe.SliceData(arr_uvs),
		}
	}

	return mesh, nil
}
