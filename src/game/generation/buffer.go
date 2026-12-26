package generation

import (
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CVXmcClone/src/game/generation/fastnoise"
	"github.com/StoneTrench/CovarexEngine/engine/core/math"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

type Buffer[T math.Number] struct {
	array  []T
	sizeZ  int
	sizeXZ int
}

func (b *Buffer[T]) Init(size Vec3[int]) {
	b.sizeZ = size.Z
	b.sizeXZ = size.X * size.Z
	b.array = make([]T, size.Volume())
}
func (b Buffer[T]) Len() int {
	return len(b.array)
}
func (b Buffer[T]) Set(i int, v T) {
	if 0 > i || i >= b.Len() {
		return
	}
	b.array[i] = v
}
func (b Buffer[T]) Get(i int) T {
	if 0 > i || i >= b.Len() {
		return 0
	}
	return b.array[i]
}
func (b Buffer[T]) GetXYZ(x, y, z int) T {
	return b.Get(gametypes.XYZToIndex(x, y, z, b.sizeZ, b.sizeXZ))
}
func (b Buffer[T]) GetVec3(p Vec3[int]) T {
	return b.Get(gametypes.Vec3ToIndex(p, b.sizeZ, b.sizeXZ))
}

func SampleNoise[T fastnoise.Float](dst Buffer[T], noise *fastnoise.State[T], offset Vec3[T], size Vec3[int]) {
	i := 0
	for p := range gametypes.IterateVolume(InitVec3[int](0, 0, 0), size) {
		w := offset.Add(CastVec3[T](p))
		dst.array[i] = noise.GetNoise3D(w.X, w.Y, w.Z)
		i++
	}
}
func SampleNoise2D[T fastnoise.Float](dst Buffer[T], noise *fastnoise.State[T], offset Vec2[T], size Vec2[int]) {
	i := 0
	for y := range size.Y {
		for x := range size.X {
			p := InitVec2(x, y)
			w := offset.Add(CastVec2[T](p))
			dst.array[i] = noise.GetNoise2D(w.X, w.Y)
			i++
		}
	}
}

// func Upscale[T math.Number](buf []T, x, y, z, scale_x, scale_y, scale_z int) []T {

// }
