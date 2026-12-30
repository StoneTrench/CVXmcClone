package game

import (
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"log/slog"
	"path"

	lib_env "github.com/StoneTrench/CVXmcClone/bindings/go/host/env"
	lib_resources "github.com/StoneTrench/CVXmcClone/bindings/go/host/resources"
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	abi "github.com/StoneTrench/CovarexEngine/cli/gen/library"
	"github.com/StoneTrench/CovarexEngine/engine/resources/translate"
	"github.com/StoneTrench/CovarexEngine/engine/systems/modding"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

func load_api(fsys fs.FS, ctx context.Context, RT wazero.Runtime, mods_coll *ModCollection) error {
	wasi_snapshot_preview1.Instantiate(ctx, RT)

	bindings := []modding.HostBinding{
		lib_env.LogInfo(func(_ context.Context, m api.Module, msg string) {
			slog.Info(fmt.Sprintf("(Module) (%s) %s", m.Name(), msg))
		}),
		lib_env.LogWarn(func(_ context.Context, m api.Module, msg string) {
			slog.Warn(fmt.Sprintf("(Module) (%s) %s", m.Name(), msg))
		}),
		lib_env.LogError(func(_ context.Context, m api.Module, msg string) {
			slog.Error(fmt.Sprintf("(Module) (%s) %s", m.Name(), msg))
		}),
		lib_resources.RegAddBlock(func(_ context.Context, m api.Module, block lib_resources.BlockType) abi.Result[string, string] {
			namespaceid, _, err := RegistryBlocks.Register(m.Name(), block.Name, gametypes.BlockType{
				Color:   color.RGBA(block.Color),
				IsSolid: block.IsSolid,
				Textures: block.Textures,
			})

			if err != nil {
				return abi.Err[string](err.Error())
			}

			return abi.Ok[string](namespaceid)
		}),
		lib_resources.RegGetBlock(func(_ context.Context, m api.Module, namespaceid string) abi.Result[lib_resources.BlockType, string] {
			b, err := RegistryBlocks.GetByIdent(namespaceid)
			wblock := lib_resources.BlockType{}
			if err != nil {
				return abi.Err[lib_resources.BlockType](err.Error())
			}

			wblock.Name = namespaceid
			wblock.Color = lib_resources.Color(b.Color)
			wblock.IsSolid = b.IsSolid
			return abi.Ok[string](wblock)
		}),
		lib_resources.AppendLang(func(_ context.Context, m api.Module, name string) abi.Option[string] {
			index, err := mods_coll.FindIndex(m.Name())
			if err != nil {
				return abi.Some(err.Error())
			}
			if len(name) != 5 {
				return abi.Some("name must be a string that is 5 characters long")
			}
			mod := mods_coll.Folders[index]
			json_data, err := fs.ReadFile(fsys, path.Join(mod, "assets", "lang", name+".json"))
			if err != nil {
				return abi.Some(err.Error())
			}
			mapping := make(map[string]string)
			err = json.Unmarshal(json_data, &mapping)
			if err != nil {
				return abi.Some(err.Error())
			}
			err = translate.Append(mapping)
			if err != nil {
				return abi.Some(err.Error())
			}
			return abi.None[string]()
		}),
	}

	if err := modding.InstantiateHostModules(ctx, RT, bindings); err != nil {
		return err
	}

	return nil
}
