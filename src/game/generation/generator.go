package generation

import (
	"context"

	"github.com/StoneTrench/CVXmcClone/src/game/generation/fastnoise"
	"github.com/StoneTrench/CVXmcClone/src/game/world"
	"github.com/StoneTrench/CovarexEngine/engine/core/events"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"github.com/StoneTrench/CovarexEngine/engine/systems/workers"
)

type Generator struct {
	Pool  *workers.Pool
	Level *world.Level

	HeightmapNoise *fastnoise.State[float32]
	SignalDone     events.Signal[Vec3[int32]]
	SignalError    events.Signal[error]
}

func NewGenerator(ctx context.Context, level *world.Level, seed int, wrkr_count, queue_size uint) (*Generator, error) {
	g := new(Generator)
	g.Pool = workers.NewPool(ctx, wrkr_count, queue_size)
	g.Pool.SignalError.Link(&g.SignalError)
	g.Level = level
	g.HeightmapNoise = fastnoise.New[float32]()
	g.HeightmapNoise.Seed = seed
	g.HeightmapNoise.Octaves = 6
	g.HeightmapNoise.Frequency = 0.008
	g.HeightmapNoise.Lacunarity = 2.0
	g.HeightmapNoise.Gain = 0.5

	return g, nil
}
func (g *Generator) Close(ctx context.Context) error {
	return g.Pool.Close()
}
func (g *Generator) Submit(chunk_pos Vec3[int32]) error {
	return g.Pool.Submit(func(ctx context.Context, worker uint) error {
		return GenerateChunk(ctx, worker, g, chunk_pos, g.Level.GetOrCreateChunk(chunk_pos))
	})
}
