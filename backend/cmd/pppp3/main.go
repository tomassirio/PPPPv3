// pppp3 is the one binary of PPPPv3. The first argument picks the role:
//
//	pppp3 brain     web, API, game rules (one pod)
//	pppp3 worker    runs consoles for the brain (one pod per node)
//	pppp3 console   one GBA, spoken to over fd 3 (started by a worker, never by hand)
//	pppp3 import-v2 F  load PPPPv2 Trainer Scores ("email,trainer_score" lines; F "-" is stdin)
//	pppp3 import-veterans-v1 F  load v1's archive (backend-data.tgz): AAAA's Red, v1's players' reward (F "-" is stdin)
//	pppp3 import-veterans-v1 players F  load v1's players: emails, one per line (v1 Redis: HKEYS allowlist)
//	pppp3 import-veterans-v2 F  load a tar of v2's saves ({email}/{cartridge}.sav): the v2 veterans
//	pppp3 reset-world --yes  wipe every Pib's game before launch (only while the launch gate is closed)
//	pppp3 replay READER… [--dry-run]  rebuild feed|turf|score|dex|all from the event streams
//	pppp3 archive   move events older than PPPP_EVENTS_KEEP from Redis to <data>/events (a daily CronJob)
//	pppp3 version   print the version
//	pppp3 dev-save F GROUP NUM X Y  move a battery save so CONTINUE starts on that map and tile (dev)
//	pppp3 dev-seed [-n 24] [-clear]  fill the database with seed Pibs, or remove them (PPPP_DEV_TOOLS=true)
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/tomassirio/PPPPv3/backend/internal/app"
	"github.com/tomassirio/PPPPv3/backend/internal/emu"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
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
	case "import-veterans-v1", "import-veterans-v2":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.ImportVeterans(ctx, cfg, os.Args[1][len("import-veterans-"):], os.Args[2:])
		}
	case "reset-world":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.ResetWorld(ctx, cfg, os.Args[2:], os.Stdout)
		}
	case "replay":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.Replay(ctx, cfg, os.Args[2:], os.Stdout)
		}
	case "archive":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.ArchiveEvents(ctx, cfg, os.Stdout)
		}
	case "console":
		err = emu.Run(os.NewFile(3, "wire"))
	case "version":
		fmt.Println(version)
	case "dev-save":
		err = devSave(os.Args[2:])
	case "dev-seed":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.DevSeed(ctx, cfg, os.Args[2:])
		}
	default:
		err = fmt.Errorf("unknown role %q", os.Args[1])
	}
	if err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

// devSave moves a .sav in place: pppp3 dev-save F GROUP NUM X Y.
func devSave(args []string) error {
	if len(args) != 5 {
		return fmt.Errorf("usage: pppp3 dev-save FILE GROUP NUM X Y")
	}
	var n [4]int
	for i, a := range args[1:] {
		v, err := strconv.ParseInt(a, 10, 16)
		if err != nil {
			return fmt.Errorf("dev-save: %w", err)
		}
		n[i] = int(v)
	}
	sav, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	if err := gen3.MoveSave(sav, int8(n[0]), int8(n[1]), int16(n[2]), int16(n[3])); err != nil {
		return fmt.Errorf("dev-save %s: %w", args[0], err)
	}
	return os.WriteFile(args[0], sav, 0o644)
}
