package gametypes

import (
	"image/color"

	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

type BlockId uint16
type BlockType struct {
	IsSolid bool
	Color   color.RGBA
}

type ModelId uint16

// BlockModel is the model for a single block, a single voxel in the chunk.
//
// The local size of a voxel from the referencepoint of the vertices is 1x1x1.
type BlockModel struct {
	// CullAdjacent tells the renderer which face it covers fully.
	CullAdjacent [CRD_LEN]bool // 6

	// Triangles
	Vertices []Vec3[float32] // v
	Indicies []uint          // n * 3
	UvPosits []Vec2[float32] // n * 3
	Texture  []TextureId     // n
	Normals  []Vec3[float32] // n

	// TrisCull which side a triangle is attached to. If the adjacent voxel culls this direction, all of these triangles get skipped.
	TrisCull []Cardinal // n
}

type TextureId uint32
