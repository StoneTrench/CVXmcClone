package gametypes

import (
	"image/color"
)

type BlockType struct {
	IsSolid bool
	Color   color.RGBA

	// TODO Replace with block model
	Textures [6]string
}
