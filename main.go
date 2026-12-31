package main

import (
	"log/slog"
	"net"

	"github.com/StoneTrench/CVXmcClone/src/client"
	clog "github.com/StoneTrench/CovarexEngine/engine/core/log"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"

	"net/http"
	_ "net/http/pprof"
)

func main() {
	fsys, err := wfs.NewOSFS(".")
	if err != nil {
		panic(err)
	}
	log, err := clog.NewLogger(fsys, "logs/latest.log")
	if err != nil {
		panic(err)
	}
	slog.SetDefault(log)

	listener, err := net.Listen("tcp", "127.0.0.1:6060")
	if err != nil {
		log.Error("profiling listener:", "error", err)
		return
	}

	log.Info("Profiling server listening at http://127.0.0.1:6060/debug/pprof/")

	go func() {
		if err := http.Serve(listener, nil); err != nil {
			log.Error("Profiling server stopped:", "error", err)
		}
	}()

	log.Info(platform.GetApplicationLabel())
	err = client.Init(fsys, log.WithGroup("Client"))
	if err != nil {
		log.Error(err.Error())
		return
	}
}
