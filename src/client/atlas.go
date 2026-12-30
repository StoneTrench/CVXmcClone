package client

import (
	"github.com/StoneTrench/CovarexEngine/engine/resources/assets"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func buildTextureAtlas(reg *assets.Registry[[4][2]float32], modules []string, names []string, imgs []*rl.Image) (rl.Texture2D, error) {
	const AtlasWidth = 2048

	var x int32 = 0
	var y int32 = 0
	var maxHeight int32 = 0

	positions := make([][4]int32, len(imgs))

	for i, img := range imgs {
		if (x + img.Width) > AtlasWidth {
			y += maxHeight
			x = 0
			maxHeight = 0
		}

		uv := [4]int32{
			x,
			y,
			img.Width,
			img.Height,
		}
		x += img.Width
		maxHeight = max(maxHeight, img.Height)
		positions[i] = uv
	}

	atlasHeight := int(y + maxHeight)

	atlas := rl.GenImageColor(AtlasWidth, atlasHeight, rl.Black)
	defer rl.UnloadImage(atlas)

	for i, pos := range positions {
		x, y, w, h := pos[0], pos[1], pos[2], pos[3]
		dx, dy, dw, dh := float32(x), float32(y), float32(w), float32(h)

		dx /= AtlasWidth
		dy /= float32(atlasHeight)
		dw /= AtlasWidth
		dh /= float32(atlasHeight)

		_, _, err := reg.Register(modules[i], names[i], [4][2]float32{
			{dx, dy},
			{dx, dy + dh},
			{dx + dw, dy + dh},
			{dx + dw, dy},
		})
		if err != nil {
			return rl.Texture2D{}, err
		}

		rl.ImageDrawImage(atlas, imgs[i], x, y, rl.White)
		rl.UnloadImage(imgs[i])
	}

	return rl.LoadTextureFromImage(atlas), nil

	// https://lisyarus.github.io/blog/posts/texture-packing.html
}
