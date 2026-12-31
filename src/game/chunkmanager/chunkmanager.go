package chunkmanager

import (
	"github.com/StoneTrench/CovarexEngine/engine/core/events"
	vec "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

type ChunkManager struct {
	SignalChunkChanged events.Signal[vec.Vec3[int32]]
	SignalChunkGenerated events.Signal[vec.Vec3[int32]]
}

