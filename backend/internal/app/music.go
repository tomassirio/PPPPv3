package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/emu"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

type musicKey struct {
	game carts.Game
	song uint16
}

type musicBlob struct {
	meta emu.MusicMeta
	gz   []byte // gzipped 16384 Hz WAV
}

type musicCall struct {
	done chan struct{}
	blob musicBlob
	err  error
}

const (
	ostHeaderLen = 20
	ostMagic     = "OST2"
)

func encodeOST(wav []byte, meta emu.MusicMeta) (musicBlob, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
	if err != nil {
		return musicBlob{}, err
	}
	if _, err := zw.Write(wav); err != nil {
		return musicBlob{}, err
	}
	if err := zw.Close(); err != nil {
		return musicBlob{}, err
	}
	return musicBlob{meta: meta, gz: buf.Bytes()}, nil
}

func writeOSTFile(path string, b musicBlob) {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".ost-*")
	if err != nil {
		return
	}
	var hdr [ostHeaderLen]byte
	copy(hdr[0:4], ostMagic)
	binary.LittleEndian.PutUint32(hdr[4:8], b.meta.LoopStart)
	binary.LittleEndian.PutUint32(hdr[8:12], b.meta.LoopEnd)
	binary.LittleEndian.PutUint32(hdr[12:16], b.meta.SampleRate)
	if b.meta.Loops {
		binary.LittleEndian.PutUint32(hdr[16:20], 1)
	}
	_, err1 := tmp.Write(hdr[:])
	_, err2 := tmp.Write(b.gz)
	err3 := tmp.Close()
	if err1 == nil && err2 == nil && err3 == nil {
		if os.Rename(tmp.Name(), path) == nil {
			return
		}
	}
	_ = os.Remove(tmp.Name())
}

func readOSTFile(path string) (musicBlob, bool) {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) <= ostHeaderLen || string(raw[0:4]) != ostMagic {
		return musicBlob{}, false
	}
	return musicBlob{
		meta: emu.MusicMeta{
			LoopStart:  binary.LittleEndian.Uint32(raw[4:8]),
			LoopEnd:    binary.LittleEndian.Uint32(raw[8:12]),
			SampleRate: binary.LittleEndian.Uint32(raw[12:16]),
			Loops:      binary.LittleEndian.Uint32(raw[16:20])&1 != 0,
		},
		gz: raw[ostHeaderLen:],
	}, true
}

// musicHandler serves GET /api/v1/music/{game}/{song}: a 1x-speed 16384 Hz WAV rendered from the
// server's cartridge via headless mGBA, pre-gzipped and cached under <dataDir>/ost/v2/<game>/<song>.ost.
// A low-priority background goroutine pre-warms all BGM tracks, then the effects, on startup so players hit disk cache.
func musicHandler(ctx context.Context, cs *carts.Service, dataDir string) http.HandlerFunc {
	cacheRoot := filepath.Join(dataDir, "ost", "v4")
	var mu sync.Mutex
	inflight := make(map[musicKey]*musicCall)
	// Cap concurrent headless renders so uncached spikes never starve the brain on a Pi.
	sem := make(chan struct{}, 2)

	cachePath := func(k musicKey) string {
		return filepath.Join(cacheRoot, string(k.game), strconv.Itoa(int(k.song))+".ost")
	}
	// The effects and fanfares have a root of their own, looked in first: v4 cut them to 0.7 s.
	effectPath := func(k musicKey) string {
		return filepath.Join(dataDir, "ost", "fx1", string(k.game), strconv.Itoa(int(k.song))+".ost")
	}
	cached := func(k musicKey) (musicBlob, bool) {
		if b, ok := readOSTFile(effectPath(k)); ok {
			return b, true
		}
		return readOSTFile(cachePath(k))
	}

	renderWith := func(key musicKey, rom []byte, driver *gen3.SoundDriver) (musicBlob, error) {
		if !driver.ValidSong(key.song) {
			return musicBlob{}, carts.ErrNotFound
		}
		p := cachePath(key)
		if _, effect := driver.Player(key.song); effect {
			p = effectPath(key)
		}
		if b, ok := readOSTFile(p); ok {
			return b, nil
		}
		wav, meta, err := emu.RenderSong(rom, driver, key.song)
		if err != nil {
			return musicBlob{}, err
		}
		blob, err := encodeOST(wav, meta)
		if err != nil {
			return musicBlob{}, err
		}
		writeOSTFile(p, blob)
		return blob, nil
	}

	loadOrRender := func(reqCtx context.Context, key musicKey) (musicBlob, error) {
		if b, ok := cached(key); ok {
			return b, nil
		}

		// Single-flight per (game, song) so concurrent players share one render.
		mu.Lock()
		if c, ok := inflight[key]; ok {
			mu.Unlock()
			select {
			case <-c.done:
				return c.blob, c.err
			case <-reqCtx.Done():
				return musicBlob{}, reqCtx.Err()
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

			if b, ok := cached(key); ok {
				c.blob = b
				return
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
			c.blob, c.err = renderWith(key, rom, driver)
		}()

		select {
		case <-c.done:
			return c.blob, c.err
		case <-reqCtx.Done():
			return musicBlob{}, reqCtx.Err()
		}
	}

	// Low-priority background pre-warmer: renders every BGM track and effect for uploaded cartridges once ever
	// (persisted on <dataDir>/ost/v2) so route/battle transitions hit disk cache with zero render wait.
	go func() {
		select {
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return
		}
		for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
			if ctx.Err() != nil {
				return
			}
			cart, err := cs.ForGame(ctx, g)
			if err != nil {
				continue
			}
			rom, err := cs.Load(ctx, cart.ID)
			if err != nil {
				continue
			}
			driver, ok := gen3.FindSoundDriver(rom)
			if !ok {
				continue
			}
			rendered := 0
			for _, id := range driver.EffectSongs() {
				_ = os.Remove(cachePath(musicKey{game: g, song: id})) // v4's cut ones, before anybody asks
			}
			for _, id := range append(driver.BGMSongs(), driver.EffectSongs()...) {
				if ctx.Err() != nil {
					return
				}
				key := musicKey{game: g, song: id}
				if _, ok := cached(key); ok {
					continue
				}
				// Acquire 1 semaphore slot only when idle so live player requests take priority.
				select {
				case sem <- struct{}{}:
				case <-ctx.Done():
					return
				}
				_, err := renderWith(key, rom, driver)
				<-sem
				if err == nil {
					rendered++
				}
				select {
				case <-time.After(150 * time.Millisecond):
				case <-ctx.Done():
					return
				}
			}
			if rendered > 0 {
				slog.Info("music cache warmed", "game", g, "rendered", rendered)
			}
		}
	}()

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
		blob, err := loadOrRender(r.Context(), musicKey{game: g, song: uint16(n)})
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
		if blob.meta.Loops {
			w.Header().Set("X-Music-Loop", "1")
		} else {
			w.Header().Set("X-Music-Loop", "0")
		}
		w.Header().Set("X-Music-Loop-Start", fmt.Sprintf("%.6f", blob.meta.LoopStartSeconds()))
		w.Header().Set("X-Music-Loop-End", fmt.Sprintf("%.6f", blob.meta.LoopEndSeconds()))

		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.Itoa(len(blob.gz)))
			_, _ = w.Write(blob.gz)
			return
		}
		zr, err := gzip.NewReader(bytes.NewReader(blob.gz))
		if err != nil {
			web.Error(w, http.StatusInternalServerError, "corrupt music cache")
			return
		}
		defer zr.Close()
		_, _ = io.Copy(w, zr)
	}
}

// musicScoreHandler serves GET /api/v1/music/{game}/{song}/score: a compact polyphonic note
// transcription parsed directly from the cartridge's m4a bytecode, split into Reef's low tracks
// and Cinder's high tracks for live Web Audio vocal synthesis in the menus.
func musicScoreHandler(cs *carts.Service) http.HandlerFunc {
	var mu sync.Mutex
	scores := make(map[musicKey][]byte) // gzipped JSON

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
		key := musicKey{game: g, song: uint16(n)}

		mu.Lock()
		gz, hit := scores[key]
		mu.Unlock()

		if !hit {
			cart, err := cs.ForGame(r.Context(), g)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				if errors.Is(err, carts.ErrNotFound) {
					web.Error(w, http.StatusNotFound, "cartridge not found")
					return
				}
				slog.Error("music score cart", "game", g, "song", n, "err", err)
				web.Error(w, http.StatusInternalServerError, "could not load cartridge")
				return
			}
			rom, err := cs.Load(r.Context(), cart.ID)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				slog.Error("music score rom", "game", g, "song", n, "err", err)
				web.Error(w, http.StatusInternalServerError, "could not load cartridge")
				return
			}
			driver, ok := gen3.FindSoundDriver(rom)
			if !ok {
				web.Error(w, http.StatusInternalServerError, "sound driver not found in cartridge")
				return
			}
			if !driver.ValidSong(key.song) {
				web.Error(w, http.StatusNotFound, "song not found")
				return
			}
			sc, err := gen3.ParseSongScore(rom, driver, key.song)
			if err != nil {
				slog.Error("music score parse", "game", g, "song", n, "err", err)
				web.Error(w, http.StatusInternalServerError, "could not parse song")
				return
			}
			raw, err := json.Marshal(sc)
			if err != nil {
				web.Error(w, http.StatusInternalServerError, "could not encode song")
				return
			}
			var buf bytes.Buffer
			zw, _ := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
			_, _ = zw.Write(raw)
			_ = zw.Close()
			gz = buf.Bytes()

			mu.Lock()
			scores[key] = gz
			mu.Unlock()
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.Itoa(len(gz)))
			_, _ = w.Write(gz)
			return
		}
		zr, err := gzip.NewReader(bytes.NewReader(gz))
		if err != nil {
			web.Error(w, http.StatusInternalServerError, "corrupt score cache")
			return
		}
		defer zr.Close()
		_, _ = io.Copy(w, zr)
	}
}
