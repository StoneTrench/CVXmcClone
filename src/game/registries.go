package game

import (
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CovarexEngine/engine/resources/assets"
)

var RegistryBlocks = assets.NewRegistry[gametypes.BlockType]("blocks")
