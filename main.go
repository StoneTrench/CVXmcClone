package main

import (
	"log/slog"

	"github.com/StoneTrench/CVXmcClone/src/client"
	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
)

func main() {
	vfs, err := wfs.NewOSFS(".")
	if err != nil {
		panic(err)
	}

	err = client.Init(vfs)
	if err != nil {
		slog.Error(err.Error())
		panic(err)
	}
}
