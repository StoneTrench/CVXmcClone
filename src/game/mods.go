package game

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"path"

	"github.com/StoneTrench/CovarexEngine/engine/systems/modding"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type ModCollection struct {
	modding.HeaderCollection
	Folders []string
	Modules []api.Module
}

func (m *ModCollection) Init() *ModCollection {
	m.HeaderCollection.Init()
	return m
}

func LoadModHeaders(fsys fs.FS, log *slog.Logger) (*ModCollection, error) {
	log.Info("Loading mod headers")

	coll := new(ModCollection).Init()

	fullpath := "mods"

	entries, err := fs.ReadDir(fsys, fullpath)
	if err != nil {
		return nil, err
	}
	for _, ent := range entries {
		if ent.IsDir() {
			fldr_path := path.Join(fullpath, ent.Name())
			about_path := path.Join(fldr_path, "about.json")
			data, err := fs.ReadFile(fsys, about_path)
			if err != nil {
				return nil, fmt.Errorf("error at %s: %w", about_path, err)
			}

			var head modding.GuestModuleHeader
			err = modding.ParseJsonHeader(data, &head)
			if err != nil {
				return nil, fmt.Errorf("error at %s: %w", about_path, err)
			}
			coll.Add(head)
			coll.Folders = append(coll.Folders, fldr_path)
		}
	}

	issues := modding.CheckForHeaderIssues(coll.HeaderCollection)
	for _, is := range issues {
		switch is.Severity {
		case modding.IssueSeverityInfo:
			log.Info(is.Error())
		case modding.IssueSeverityWarning:
			log.Warn(is.Error())
		case modding.IssueSeverityError:
			log.Error(is.Error())
		}
	}
	log.Info("Loaded mod headers")

	return coll, nil
}
func LoadModWASM(fsys fs.FS, coll *ModCollection, ctx context.Context, RT wazero.Runtime) error {
	for i, head := range coll.Pairs() {
		fldr := coll.Folders[i]
		wasm_path := path.Join(fldr, "main.wasm")
		data, err := fs.ReadFile(fsys, wasm_path)
		if err != nil {
			return fmt.Errorf("failed to open wasm file: %w", err)
		}
		comp, err := RT.CompileModule(ctx, data)
		if err != nil {
			return fmt.Errorf("failed to compile module: %w", err)
		}
		defer comp.Close(ctx)

		cnf := wazero.NewModuleConfig().
			WithStartFunctions("_initialize"). // this has to be called here manually for some reason
			WithName(head.ModuleId)

		inst, err := RT.InstantiateModule(ctx, comp, cnf)
		if err != nil {
			return fmt.Errorf("failed to instantiate module: %w", err)
		}

		coll.Modules = append(coll.Modules, inst)
	}
	return nil
}
