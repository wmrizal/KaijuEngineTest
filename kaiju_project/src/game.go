package main

import (
	"game/game_host"
	"kaijuengine.com/bootstrap"
	"kaijuengine.com/build"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/klib"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
)

type Game struct{}

func (Game) PluginRegistry() []reflect.Type { return []reflect.Type{} }

func (Game) ContentDatabase() (assets.Database, error) {
	if klib.IsMobile() {
		return assets.NewArchiveDatabase("game.dat", []byte(build.ArchiveEncryptionKey))
	}
	if build.Debug {
		return assets.DebugContentDatabase{}, nil
	}
	p, err := os.Executable()
	if err == nil {
		pDir := filepath.Dir(p)
		dat := filepath.Join(pDir, "game.dat")
		if _, err := os.Stat(dat); err != nil {
			if _, err := os.Stat(filepath.Join(pDir, "../kaiju")); err == nil {
				if _, err := os.Stat(filepath.Join(pDir, "../src/go.mod")); err == nil {
					if _, err := os.Stat(filepath.Join(pDir, "../build/game.dat")); err == nil {
						dat = filepath.Join(pDir, "../build/game.dat")
					}
				}
			}
		}
		return assets.NewArchiveDatabase(dat, []byte(build.ArchiveEncryptionKey))
	} else {
		return assets.NewArchiveDatabase("game.dat", []byte(build.ArchiveEncryptionKey))
	}
}

func (Game) Launch(host *engine.Host) {
	gh := game_host.NewGameHost(host)
	host.SetGame(gh)
	// This project builds its scene in code, so a missing entry stage is not
	// an error: fall through to MainLoaded with an empty result.
	startStage := engine.LaunchParams.StartStage
	if startStage == "" {
		startStage, _ = host.AssetDatabase().ReadText(stages.EntryPointAssetKey)
	}
	if startStage == "" {
		slog.Info("no entry point stage set, starting code-only scene")
		gh.MainLoaded(host, stages.LoadResult{})
		return
	}
	stageData, err := host.AssetDatabase().Read(startStage)
	if err != nil {
		slog.Error("failed to read the entry point stage", "stage", startStage, "error", err)
		host.Close()
		return
	}
	s, err := stages.Deserialize(stageData)
	if err != nil {
		slog.Error("failed to deserialize the entry point stage", "stage", startStage, "error", err)
		host.Close()
		return
	}
	gh.MainLoaded(host, s.Load(host))
}

func getGame() bootstrap.GameInterface { return Game{} }
