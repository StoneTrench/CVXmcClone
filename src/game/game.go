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
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/tetratelabs/wazero"
)

var GameLevel *world.Level
var ChunkGen *generation.Generator
var CTX context.Context
var WazRuntime wazero.Runtime

func Init(fsys fs.FS, log *slog.Logger) error {
	log.Info(platform.GetApplicationLabel())

	coll, err := LoadModHeaders(fsys)
	if err != nil {
		log.Error(err.Error())
		return err
	}

	CTX = context.Background()
	WazRuntime = wazero.NewRuntime(CTX)
	err = load_api(fsys, CTX, WazRuntime, coll)
	if err != nil {
		log.Error(err.Error())
	}
	_, _, err = RegistryBlocks.Register("engine", "unknown", gametypes.BlockType{
		IsSolid: true,
		Color:   color.RGBA{248, 0, 248, 255},
	})
	if err != nil {
		return err
	}

	err = LoadModWASM(fsys, coll, CTX, WazRuntime)
	if err != nil {
		log.Error(err.Error())
	}

	GameLevel = world.NewLevel()
	ChunkGen, err = generation.NewGenerator(CTX, GameLevel, 1337, 8, 1000)
	ChunkGen.SignalError.Subscribe(func(err error) error {
		log.Error(err.Error())
		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func Close() error {
	var err_list []error

	if err := ChunkGen.Close(CTX); err != nil {
		err_list = append(err_list, err)
	}
	if err := WazRuntime.Close(CTX); err != nil {
		err_list = append(err_list, err)
	}

	return errors.Join(err_list...)
}
