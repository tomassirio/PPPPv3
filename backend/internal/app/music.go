package app

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/emu"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

type musicKey struct {
	game carts.Game
	song uint16
}

type musicCall struct {
	done chan struct{}
	wav  []byte
	meta emu.MusicMeta
	err  error
}

// musicHandler serves GET /api/v1/music/{game}/{song}: a 1x-speed WAV rendered on demand from the
// server's cartridge via headless mGBA and cached on disk under <dataDir>/ost/<game>/<song>.wav.
// Response headers carry exact loop points (X-Music-Loop, X-Music-Loop-Start, X-Music-Loop-End)
// for Web Audio's AudioBufferSourceNode.
func musicHandler(cs *carts.Service, dataDir string) http.HandlerFunc {
	cacheRoot := filepath.Join(dataDir, "ost")
	var mu sync.Mutex
	inflight := make(map[musicKey]*musicCall)
	// Cap concurrent headless renders so uncached spikes never starve the brain on a Pi.
	sem := make(chan struct{}, 2)

	loadOrRender := func(ctx context.Context, key musicKey) ([]byte, emu.MusicMeta, error) {
		p := filepath.Join(cacheRoot, string(key.game), strconv.Itoa(int(key.song))+".wav")
		if wav, err := os.ReadFile(p); err == nil {
			if meta, ok := emu.ParseMusicMeta(wav); ok {
				return wav, meta, nil
			}
		}

		// Single-flight per (game, song) so concurrent players share one render.
		mu.Lock()
		if c, ok := inflight[key]; ok {
			mu.Unlock()
			select {
			case <-c.done:
				return c.wav, c.meta, c.err
			case <-ctx.Done():
				return nil, emu.MusicMeta{}, ctx.Err()
			}
		}
		c := &musicCall{done: make(chan struct{})}
		inflight[key] = c
		mu.Unlock()

		go func() {
			defer func() {
				mu.Lock()
				delete(inflight, key)
				mu.Unlock()
				close(c.done)
			}()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Re-check disk in case another call just finished writing it.
			if wav, err := os.ReadFile(p); err == nil {
				if meta, ok := emu.ParseMusicMeta(wav); ok {
					c.wav, c.meta = wav, meta
					return
				}
			}

			cart, err := cs.ForGame(context.Background(), key.game)
			if err != nil {
				c.err = err
				return
			}
			rom, err := cs.Load(context.Background(), cart.ID)
			if err != nil {
				c.err = err
				return
			}
			driver, ok := gen3.FindSoundDriver(rom)
			if !ok {
				c.err = errors.New("sound driver not found in cartridge")
				return
			}
			if !driver.ValidSong(key.song) {
				c.err = carts.ErrNotFound
				return
			}
			wav, meta, err := emu.RenderSong(rom, driver, key.song)
			if err != nil {
				c.err = err
				return
			}

			// Cache atomically on disk; best-effort (still serve the rendered audio on write error).
			if dir := filepath.Dir(p); os.MkdirAll(dir, 0o755) == nil {
				if tmp, err := os.CreateTemp(dir, ".ost-*"); err == nil {
					_, werr := tmp.Write(wav)
					cerr := tmp.Close()
					if werr == nil && cerr == nil {
						if err := os.Rename(tmp.Name(), p); err != nil {
							_ = os.Remove(tmp.Name())
						}
					} else {
						_ = os.Remove(tmp.Name())
					}
				}
			}
			c.wav, c.meta = wav, meta
		}()

		select {
		case <-c.done:
			return c.wav, c.meta, c.err
		case <-ctx.Done():
			return nil, emu.MusicMeta{}, ctx.Err()
		}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		g := carts.Game(r.PathValue("game"))
		switch g {
		case carts.GameRuby, carts.GameSapphire, carts.GameEmerald:
		default:
			web.Error(w, http.StatusNotFound, "unknown game")
			return
		}
		n, err := strconv.Atoi(r.PathValue("song"))
		if err != nil || n < 1 || n >= 2048 {
			web.Error(w, http.StatusNotFound, "invalid song id")
			return
		}
		wav, meta, err := loadOrRender(r.Context(), musicKey{game: g, song: uint16(n)})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			if errors.Is(err, carts.ErrNotFound) {
				web.Error(w, http.StatusNotFound, "song not found")
				return
			}
			slog.Error("music render", "game", g, "song", n, "err", err)
			web.Error(w, http.StatusInternalServerError, "could not render song")
			return
		}

		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.Header().Set("Vary", "Accept-Encoding")
		if meta.Loops {
			w.Header().Set("X-Music-Loop", "1")
		} else {
			w.Header().Set("X-Music-Loop", "0")
		}
		w.Header().Set("X-Music-Loop-Start", fmt.Sprintf("%.6f", meta.LoopStartSeconds()))
		w.Header().Set("X-Music-Loop-End", fmt.Sprintf("%.6f", meta.LoopEndSeconds()))

		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			zw, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
			_, _ = zw.Write(wav)
			_ = zw.Close()
			return
		}
		_, _ = w.Write(wav)
	}
}
