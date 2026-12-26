package game

import (
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CovarexEngine/engine/resources"
)

var RegistryBlocks = new(resources.Registry[gametypes.BlockType, gametypes.BlockId]).Init("blocks")
