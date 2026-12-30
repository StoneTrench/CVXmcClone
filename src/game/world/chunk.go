package world

import (
	"fmt"

	. "github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"github.com/StoneTrench/CovarexEngine/engine/core/slices"
)

type Chunk struct {

	// The intention with this flag, is to allow setting blocks to chunks that haven't been generated yet,
	// and when the chunk gets generated, these values would get overlaid on it, preserving them, as if the
	// chunk was always there.
	IsGenerated bool

	Data      slices.PackedUIntArray[uint32]
	IdToIdent []string
	IdentToId map[string]uint32
}

func NewChunk() *Chunk {
	c := &Chunk{
		IsGenerated: false,
		IdentToId:   make(map[string]uint32),
	}
	c.Data.InitSize(1, CHUNK_VOLUME)
	return c
}

func (c *Chunk) SetBlock(local_pos Vec3[int32], ident string) error {
	i := Vec3ToIndex(local_pos, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)
	if i < 0 || i >= CHUNK_VOLUME {
		return fmt.Errorf("outside the bounds of the chunk")
	}
	id, found := c.IdentToId[ident]
	if !found {
		id = uint32(len(c.IdToIdent))
		c.IdToIdent = append(c.IdToIdent, ident)
		c.IdentToId[ident] = id
	}
	return c.Data.Set(int(i), id)
}
func (c *Chunk) GetBlock(local_pos Vec3[int32]) (string, error) {
	i := Vec3ToIndex(local_pos, CHUNK_SIZE_Z, CHUNK_LAYER_XZ)
	if i < 0 || i >= CHUNK_VOLUME {
		return "", fmt.Errorf("outside the bounds of the chunk")
	}
	id, err := c.Data.Get(int(i))
	if err != nil {
		return "", err
	}
	return c.IdToIdent[id], nil
}
