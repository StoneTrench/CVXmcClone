package world

import (
	"fmt"
	"sync"

	. "github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	. "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
)

// TODO: Split the level into regions, which is good for when you want to generate large structures.
// Because then chunks can query the region to see if they should place a structure in themselves.
// Also then each region can have a mutex, meaning the whole level doesnt get locked whenever something changes.
// But for now I literally don't give a crab.

type Level struct {
	mu     sync.RWMutex
	chunks map[Vec3[int32]]*Chunk
}

func NewLevel() *Level {
	return &Level{
		chunks: make(map[Vec3[int32]]*Chunk),
	}
}

func (l *Level) GetChunk(chunk_pos Vec3[int32]) *Chunk {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if chunk, exists := l.chunks[chunk_pos]; exists {
		return chunk
	}

	return nil
}
func (l *Level) GetOrCreateChunk(chunk_pos Vec3[int32]) *Chunk {
	l.mu.Lock()
	defer l.mu.Unlock()
	if chunk, exists := l.chunks[chunk_pos]; exists {
		return chunk
	}

	chunk := NewChunk()
	l.chunks[chunk_pos] = chunk

	return chunk
}
func (l *Level) SetChunk(chunk_pos Vec3[int32], chunk *Chunk) {
	chunk_copy := *chunk
	l.SetChunkDirectly(chunk_pos, &chunk_copy)
}
func (l *Level) SetChunkDirectly(chunk_pos Vec3[int32], chunk *Chunk) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.chunks[chunk_pos] = chunk
}
func (l *Level) DeleteChunk(chunk_pos Vec3[int32]) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.chunks, chunk_pos)
}

func (l *Level) SetBlock(level_pos Vec3[int32], ident string) error {
	chunk := l.GetChunk(WorldToChunk(level_pos))
	if chunk == nil {
		return fmt.Errorf("outside the bounds of the level")
	}

	return chunk.SetBlock(WorldToLocal(level_pos), ident)
}
func (l *Level) GetBlock(level_pos Vec3[int32]) (string, error) {
	chunk := l.GetChunk(WorldToChunk(level_pos))
	if chunk == nil {
		return "", fmt.Errorf("outside the bounds of the level")
	}
	return chunk.GetBlock(WorldToLocal(level_pos))
}
