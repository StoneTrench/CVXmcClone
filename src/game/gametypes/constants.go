package gametypes

import (
	"iter"

	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"golang.org/x/exp/constraints"
)

const CHUNK_SIZE_X_EXP = 6 // left/right
const CHUNK_SIZE_Y_EXP = 6 // up/down
const CHUNK_SIZE_Z_EXP = 6 // front/back

const CHUNK_SIZE_X = 1 << CHUNK_SIZE_X_EXP
const CHUNK_SIZE_Y = 1 << CHUNK_SIZE_Y_EXP
const CHUNK_SIZE_Z = 1 << CHUNK_SIZE_Z_EXP

const CHUNK_SIZE_X_MASK = CHUNK_SIZE_X - 1
const CHUNK_SIZE_Y_MASK = CHUNK_SIZE_Y - 1
const CHUNK_SIZE_Z_MASK = CHUNK_SIZE_Z - 1

const CHUNK_LAYER_XZ = CHUNK_SIZE_X * CHUNK_SIZE_Z
const CHUNK_LAYER_XY = CHUNK_SIZE_X * CHUNK_SIZE_Y
const CHUNK_LAYER_YZ = CHUNK_SIZE_Y * CHUNK_SIZE_Z

const CHUNK_VOLUME = CHUNK_SIZE_X * CHUNK_SIZE_Y * CHUNK_SIZE_Z

const OBJECT_VOXEL_SIZE = 0.5
const OBJECT_CHUNK_SIZE_X = CHUNK_SIZE_X * OBJECT_VOXEL_SIZE
const OBJECT_CHUNK_SIZE_Y = CHUNK_SIZE_Y * OBJECT_VOXEL_SIZE
const OBJECT_CHUNK_SIZE_Z = CHUNK_SIZE_Z * OBJECT_VOXEL_SIZE

// IterateVolumeXYZ iterates the 3d volume defined by the size.
func IterateVolumeXYZ[T constraints.Integer](min_x, min_y, min_z, max_x, max_y, max_z T) iter.Seq[[3]T] {
	return func(yield func([3]T) bool) {
		for y := min_y; y < max_y; y++ {
			for x := min_x; x < max_x; x++ {
				for z := min_z; z < max_z; z++ {
					if !yield([3]T{x, y, z}) {
						return
					}
				}
			}
		}
	}
}

// IterateVolume iterates the volume defined by min and max.
func IterateVolume[T constraints.Integer](min Vec3[T], max Vec3[T]) iter.Seq[Vec3[T]] {
	return func(yield func(Vec3[T]) bool) {
		for y := min.Y; y < max.Y; y++ {
			for x := min.X; x < max.X; x++ {
				for z := min.Z; z < max.Z; z++ {
					if !yield(InitVec3(x, y, z)) {
						return
					}
				}
			}
		}
	}
}

// IterateChunk iterates the chunk.
func IterateChunk() iter.Seq[Vec3[int32]] {
	return func(yield func(Vec3[int32]) bool) {
		for y := range int32(CHUNK_SIZE_Y) {
			for x := range int32(CHUNK_SIZE_X) {
				for z := range int32(CHUNK_SIZE_Z) {
					if !yield(InitVec3(x, y, z)) {
						return
					}
				}
			}
		}
	}
}

// WorldToChunk finds which chunk the position is in.
func WorldToChunk(pos Vec3[int32]) (chunk Vec3[int32]) {
	chunk.X = pos.X >> CHUNK_SIZE_X_EXP
	chunk.Y = pos.Y >> CHUNK_SIZE_Y_EXP
	chunk.Z = pos.Z >> CHUNK_SIZE_Z_EXP
	return chunk
}

// ChunkToWorld finds the origin of the chunk in the world.
func ChunkToWorld(pos Vec3[int32]) (chunk Vec3[int32]) {
	chunk.X = pos.X << CHUNK_SIZE_X_EXP
	chunk.Y = pos.Y << CHUNK_SIZE_Y_EXP
	chunk.Z = pos.Z << CHUNK_SIZE_Z_EXP
	return chunk
}

// WorldToLocal finds the position inside the chunk.
func WorldToLocal(pos Vec3[int32]) (local Vec3[int32]) {
	local.X = pos.X & CHUNK_SIZE_X_MASK
	local.Y = pos.Y & CHUNK_SIZE_Y_MASK
	local.Z = pos.Z & CHUNK_SIZE_Z_MASK
	return local
}

func XYZToIndex[T constraints.Integer](x, y, z, SIZE_Z, SIZE_XZ T) (index T) {
	return z + x*SIZE_Z + y*SIZE_XZ
}

// IndexToXYZ converts a flat array index into 3d coordinates in a volume.
func IndexToXYZ[T constraints.Integer](index, SIZE_X, SIZE_Z, SIZE_XZ T) (x, y, z T) {
	z = index % SIZE_Z
	y = index / SIZE_XZ
	x = (index / SIZE_Z) % SIZE_X
	return x, y, z
}

// Vec3ToIndex converts local coordinates to an index into a flat array.
func Vec3ToIndex[T constraints.Integer](local Vec3[T], SIZE_Z, SIZE_XZ T) (index T) {
	return XYZToIndex(local.X, local.Y, local.Z, SIZE_Z, SIZE_XZ)
}

// IndexToVec3 converts index into local coordinates in a volume.
func IndexToVec3[T constraints.Integer](index, SIZE_X, SIZE_Z, SIZE_XZ T) (local Vec3[T]) {
	return local.Set(IndexToXYZ(index, SIZE_X, SIZE_Z, SIZE_XZ))
}

// Vec3ToChunkIndex converts local coordinates to an index into a chunk.
func Vec3ToChunkIndex(local Vec3[int32]) (index int32) {
	return XYZToIndex(local.X, local.Y, local.Z, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)
}

// ChunkIndexToVec3 converts index into local coordinates in a chunk.
func ChunkIndexToVec3(index int32) (local Vec3[int32]) {
	return local.Set(IndexToXYZ(index, CHUNK_SIZE_X, CHUNK_SIZE_Z, CHUNK_LAYER_XZ))
}

type Cardinal uint8

const (
	CRD_PosZ Cardinal = iota
	CRD_NegZ
	CRD_PosY
	CRD_NegY
	CRD_NegX
	CRD_PosX

	CRD_BACK   = CRD_PosZ
	CRD_FRONT  = CRD_NegZ
	CRD_TOP    = CRD_PosY
	CRD_BOTTOM = CRD_NegY
	CRD_LEFT   = CRD_NegX
	CRD_RIGHT  = CRD_PosX

	CRD_SOUTH = CRD_PosZ
	CRD_NORTH = CRD_NegZ
	CRD_UP    = CRD_PosY
	CRD_DOWN  = CRD_NegY
	CRD_WEST  = CRD_NegX
	CRD_EAST  = CRD_PosX

	// CRD_LEN is many cardinal directions there are.
	CRD_LEN = 6

	// CRD_NONE is the NO CARDINAL DIRECTION sentinel value.
	CRD_NONE = 255
)

var NEIGHBOURS = [6]Vec3[int32]{
	InitVec3[int32](0, 0, 1),  // back
	InitVec3[int32](0, 0, -1), // front
	InitVec3[int32](0, 1, 0),  // top
	InitVec3[int32](0, -1, 0), // bottom
	InitVec3[int32](-1, 0, 0), // left
	InitVec3[int32](1, 0, 0),  // right
}
