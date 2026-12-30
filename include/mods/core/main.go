//go:build wasip1

package main

import (
	"errors"
	"fmt"

	env "github.com/StoneTrench/CVXmcClone/bindings/go/guest/env"
	eb "github.com/StoneTrench/CVXmcClone/bindings/go/guest/resources"
)

const ModuleId = "me.stonetrench.core"

func ToError(s *string) error {
	if s != nil {
		return errors.New(*s)
	}
	return nil
}

func RegBlock(name string, r, g, b, a uint8, sld bool) {
	textures := [6]string{
		ModuleId + ":" + name,
		ModuleId + ":" + name,
		ModuleId + ":" + name,
		ModuleId + ":" + name,
		ModuleId + ":" + name,
		ModuleId + ":" + name,
	}
	res, err := eb.RegAddBlock(eb.BlockType{
		Name:     name,
		Color:    eb.Color{R: r, G: g, B: b, A: a},
		IsSolid:  sld,
		Textures: textures,
	}).Unpack()
	if err != nil {
		env.LogError(err.Error())
	} else {
		env.LogInfo(fmt.Sprintf("Registered block: %s", res))
	}
}

func init() {
	env.LogInfo("Module initialized!")

	err := eb.AppendLang("en-us")
	if err.IsSome() {
		env.LogError(err.Value)
	}
	RegBlock("air", 255, 0, 255, 255, false)
	RegBlock("stone", 128, 128, 128, 255, true)
	RegBlock("dirt", 255, 128, 128, 255, true)
	RegBlock("grass", 128, 255, 128, 255, true)

	RegBlock("water", 51, 102, 204, 180, true)
	RegBlock("sand", 219, 205, 135, 255, true)
	RegBlock("snow", 240, 245, 255, 255, true)
	RegBlock("iron_ore", 168, 122, 90, 255, true)
	RegBlock("log", 102, 71, 43, 255, true)
	RegBlock("leaves", 58, 122, 47, 220, true)
}

func main() {}
