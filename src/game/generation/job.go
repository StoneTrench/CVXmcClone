package generation

import (
	"context"

	. "github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CVXmcClone/src/game/world"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

/*
- [ ] Buffer
	- [ ] Allocated and registered by the guest modules
	- [ ] Declared as imports and exports by phases
	- [ ]
*/

/*
Because world generation is a huge problem to tackle, for now, for the sake of simplicity (and my sanity) I will omit:
	- DAG phase resolution
	- Multiple mods can make up one world generator
		- aka for now, only one wasm instance per worker
	- Extremity bounds checking

I will still have:
	- [x] Worker pool
		- [x] One worker per instance, and one instance per worker
	- WASM instances as world generators
	- Buffers and bulk buffer operations (buffers will live inside the instance, but golang will directly read and write them and copy them out once the final chunk is done)
		- Note: WASM memory slices can become invalid when the WASM memory grows, so its pointless to store them
		- Note: pointers can be retained, as long as the allocation remains valid
		- Noise sampling and interpolation
	- Buffer to chunk translation layer
	- Phase buffers get saved after which they are immutable, but can be copied back into the module
	- Instances should be reset before beginning the work, to guarantee determinism
*/

func GenerateChunk(ctx context.Context, wrkr_id uint, gen *Generator, chunk_pos Vec3[int32], chunk *world.Chunk) error {
	noise := gen.HeightmapNoise
	offset := CastVec3[int](ChunkToWorld(chunk_pos))

	for x := range CHUNK_SIZE_X {
		for z := range CHUNK_SIZE_Z {
			dx := x + offset.X
			dz := z + offset.Z

			height := int(noise.Noise2D(dx, dz) * 10)
			for y := range CHUNK_SIZE_Y {
				dy := y + offset.Y

				pos := CastVec3[int32](InitVec3(x, y, z))

				if height > dy {
					chunk.SetBlock(pos, "me.stonetrench.core:stone") // stone
				} else if height > (dy - 1) {
					chunk.SetBlock(pos, "me.stonetrench.core:dirt") // stone
				} else {
					chunk.SetBlock(pos, "me.stonetrench.core:air") // air
				}
			}
		}
	}

	return gen.SignalDone.Emit(chunk_pos)
}
