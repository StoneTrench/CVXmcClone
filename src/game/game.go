// Package game is imported by the server and client, and contains the main systems of the game.
package game

import (
	"context"
	"errors"
	"image/color"
	"io/fs"
	"log/slog"

	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	"github.com/StoneTrench/CVXmcClone/src/game/generation"
	"github.com/StoneTrench/CVXmcClone/src/game/world"
	"github.com/StoneTrench/CovarexEngine/engine/core/log"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/tetratelabs/wazero"
)

var GameLevel *world.Level
var ChunkGen *generation.Generator
var CTX context.Context
var WazRuntime wazero.Runtime

func Init(fsys fs.FS) error {
	err := log.InitDefault(fsys, "logs", "latest.log")
	if err != nil {
		return err
	}

	slog.Info(platform.GetApplicationLabel())

	coll, err := LoadModHeaders(fsys)
	if err != nil {
		slog.Error(err.Error())
		return err
	}

	CTX = context.Background()
	WazRuntime = wazero.NewRuntime(CTX)
	err = load_api(fsys, CTX, WazRuntime, coll)
	if err != nil {
		slog.Error(err.Error())
	}
	RegistryBlocks.RegisterPanic("engine", "unknown", gametypes.BlockType{
		IsSolid: true,
		Color:   color.RGBA{248, 0, 248, 255},
	})

	err = LoadModWASM(fsys, coll, CTX, WazRuntime)
	if err != nil {
		slog.Error(err.Error())
	}

	err = RegistryBlocks.Freeze()
	if err != nil {
		slog.Error(err.Error())
	}
	_, _, _, err = RegistryBlocks.ApplyIdMap([]string{
		"engine:unknown",
		"me.stonetrench.core:air",
		"me.stonetrench.core:stone",
		"me.stonetrench.core:dirt",
		"me.stonetrench.core:grass",
		"me.stonetrench.core:water",
		"me.stonetrench.core:iron_ore",
		"me.stonetrench.core:leaves",
		"me.stonetrench.core:log",
		"me.stonetrench.core:sand",
		"me.stonetrench.core:snow",
	})
	if err != nil {
		slog.Error(err.Error())
	}

	GameLevel = world.NewLevel()
	ChunkGen, err = generation.NewGenerator(CTX, GameLevel, 1337, 32, func(err error) {
		slog.Error(err.Error())
	})
	if err != nil {
		return err
	}

	return nil
}

func Close() error {
	err_list := []error{}

	if err := ChunkGen.Close(CTX); err != nil {
		err_list = append(err_list, err)
	}
	if err := WazRuntime.Close(CTX); err != nil {
		err_list = append(err_list, err)
	}

	return errors.Join(err_list...)
}
