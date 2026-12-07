// pppp3 is the one binary of PPPPv3. The first argument picks the role:
//
//	pppp3 brain     web, API, game rules (one pod)
//	pppp3 worker    runs consoles for the brain (one pod per node)
//	pppp3 console   one GBA, spoken to over fd 3 (started by a worker, never by hand)
//	pppp3 import-v2 F  load PPPPv2 Trainer Scores ("email,trainer_score" lines; F "-" is stdin)
//	pppp3 version   print the version
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tomassirio/PPPPv3/backend/internal/app"
	"github.com/tomassirio/PPPPv3/backend/internal/emu"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
)

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: pppp3 brain|worker|console|import-v2|version")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "brain":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.RunBrain(ctx, cfg, version)
		}
	case "worker":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.RunWorker(ctx, cfg)
		}
	case "import-v2":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.ImportV2(ctx, cfg, os.Args[2:])
		}
	case "console":
		err = emu.Run(os.NewFile(3, "wire"))
	case "version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown role %q", os.Args[1])
	}
	if err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}
