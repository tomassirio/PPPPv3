package app

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen12"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// ImportVeterans is pppp3 import-veterans-v1 and import-veterans-v2: the old saves read into the
// Veterans' collections, from a tar (gzipped or not) named, or on stdin for "-".
//
//	v1: v1's archive (backend-data.tgz), its saves/pokemon-red-patched.sav: AAAA's Red, v1's players'.
//	v1 players: "import-veterans-v1 players <file|->", v1's players' emails one per line (v1's Redis
//	    allowlist hash's keys: everyone it let in, and all of them played); they replace the list.
//	v2: a tar of v2's /data/saves: {email}/{cartridge}.sav, Gold, Silver or Crystal; history/ and
//	    other games skipped; a veteran with several takes the newest.
//
// Importing again replaces what the same save stored.
func ImportVeterans(ctx context.Context, cfg config.Config, source string, args []string) error {
	players := source == "v1" && len(args) == 2 && args[0] == "players"
	if players {
		args = args[1:]
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: pppp3 import-veterans-%s <file.tar|.tgz|->%s", source, map[bool]string{true: "\n       pppp3 import-veterans-v1 players <emails.txt|->"}[source == "v1"])
	}
	in := io.Reader(os.Stdin)
	if args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	// ev:admin events the running brain's veterans reader applies (each waits for it).
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()
	svc := veterans.New(db)
	svc.Admin = writer(db, rdb, evAdmin, "veterans")
	if players {
		var emails []string
		sc := bufio.NewScanner(in)
		for sc.Scan() {
			emails = append(emails, sc.Text())
		}
		if err := sc.Err(); err != nil {
			return fmt.Errorf("import v1 players: %w", err)
		}
		n, err := svc.ImportV1Players(ctx, emails)
		if err != nil {
			return err
		}
		slog.Info("v1 players imported", "lines", len(emails), "players", n) // counts only: no emails
		return nil
	}
	cs, skipped, err := readVeterans(source, in)
	if err != nil {
		return err
	}
	mons := 0
	for _, c := range cs {
		if err := svc.Import(ctx, c); err != nil {
			return err
		}
		mons += len(c.Mons)
	}
	slog.Info("veterans imported", "source", source, "saves", len(cs), "pokemon", mons, "skipped", skipped) // counts only: no emails
	return nil
}

// readVeterans reads the collections out of a tar stream (gzip sniffed). skipped counts saves that
// would not read (never saved, a bad checksum).
func readVeterans(source string, r io.Reader) (cs []veterans.Collection, skipped int, err error) {
	br := bufio.NewReader(r)
	if magic, _ := br.Peek(2); len(magic) == 2 && magic[0] == 0x1F && magic[1] == 0x8B {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, 0, fmt.Errorf("import veterans: %w", err)
		}
		defer gz.Close()
		r = gz
	} else {
		r = br
	}
	type pick struct {
		game string
		at   time.Time
		sav  []byte
	}
	newest := map[string]pick{} // v2: by email
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, skipped, fmt.Errorf("import veterans: %w", err)
		}
		if h.Typeflag != tar.TypeReg || !strings.HasSuffix(h.Name, ".sav") || strings.HasPrefix(path.Base(h.Name), "._") { // macOS tar's AppleDouble files
			continue
		}
		name := strings.TrimPrefix(path.Clean(h.Name), "./")
		if source == "v1" {
			if path.Base(name) != "pokemon-red-patched.sav" {
				continue
			}
			sav, err := io.ReadAll(io.LimitReader(tr, 1<<20))
			if err != nil {
				return nil, skipped, err
			}
			s, err := gen12.ReadRed(sav)
			if err != nil {
				return nil, skipped, fmt.Errorf("import veterans: v1's Red: %w", err)
			}
			return []veterans.Collection{veterans.FromSave("v1", "", s)}, 0, nil
		}
		dir, file := path.Split(name)
		email := strings.Trim(dir, "/")
		if email == "" || strings.Contains(email, "/") { // history/ and deeper
			continue
		}
		game := ""
		for _, g := range []string{"crystal", "gold", "silver"} {
			if strings.Contains(strings.ToLower(file), g) {
				game = g
			}
		}
		if game == "" {
			continue
		}
		sav, err := io.ReadAll(io.LimitReader(tr, 1<<20))
		if err != nil {
			return nil, skipped, err
		}
		if _, err := gen12.ReadGSC(sav, game); err != nil {
			skipped++
			continue
		}
		if p, ok := newest[email]; !ok || h.ModTime.After(p.at) {
			newest[email] = pick{game, h.ModTime, sav}
		}
	}
	if source == "v1" {
		return nil, 0, errors.New("import veterans: no saves/pokemon-red-patched.sav in the archive")
	}
	for email, p := range newest {
		s, _ := gen12.ReadGSC(p.sav, p.game)
		cs = append(cs, veterans.FromSave("v2", email, s))
	}
	return cs, skipped, nil
}
