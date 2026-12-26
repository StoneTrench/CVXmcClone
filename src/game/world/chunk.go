package world

import (
	"fmt"

	. "github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

type Chunk struct {
	// The intention with this flag, is to allow setting blocks to chunks that haven't been generated yet,
	// and when the chunk gets generated, these values would get overlaid on it, preserving them, as if the
	// chunk was always there.
	IsGenerated bool
	Blocks      [CHUNK_VOLUME]BlockId
}

func NewChunk() *Chunk {
	return &Chunk{
		IsGenerated: false,
		Blocks:      [CHUNK_VOLUME]BlockId{},
	}
}
func (c *Chunk) SetBlock(local_pos Vec3[int32], id BlockId) error {
	i := Vec3ToIndex(local_pos, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)
	if i < 0 || i >= CHUNK_VOLUME {
		return fmt.Errorf("outside the bounds of the chunk")
	}

	c.Blocks[i] = id
	return nil
}
func (c *Chunk) GetBlock(local_pos Vec3[int32]) (BlockId, error) {
	i := Vec3ToIndex(local_pos, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)
	if i < 0 || i >= CHUNK_VOLUME {
		return 0, fmt.Errorf("outside the bounds of the chunk")
	}

	return c.Blocks[i], nil
}
