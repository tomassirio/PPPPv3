package gen3

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrNoDialoguePatch: no team dialogue patch table exists for this ROM revision / side.
var ErrNoDialoguePatch = errors.New("no team dialogue patch for this ROM revision")

//go:embed dialogue_data.json
var dialogueDataJSON []byte

type dialogueEntry struct {
	Addr string   `json:"addr"` // ROM address "0x08XXXXXX"
	Head string   `json:"head"` // hex prefix of original ROM bytes at Addr
	Refs []string `json:"refs"` // verified 4-byte LE pointer sites referencing Addr
	Text string   `json:"text"` // replacement text (plain UTF-8 + Gen 3 placeholders)
}

var dialogueTables = func() map[string][]dialogueEntry {
	var m map[string][]dialogueEntry
	if err := json.Unmarshal(dialogueDataJSON, &m); err != nil {
		panic(fmt.Sprintf("gen3: invalid dialogue_data.json: %v", err))
	}
	return m
}()

// dialogueLineMax is the conservative character width per line in Gen 3's 208px dialogue box.
const dialogueLineMax = 34

// PatchTeamDialogues rewrites Team Aqua and Team Magma dialogues across Ruby 1.2 (Aqua player),
// Sapphire 1.2 (Magma player), and Emerald (per side: Aqua or Magma wildcard) to match PPPPv3's
// turf-war narrative. Strings that fit within the original byte length are patched in place;
// longer strings are relocated into freeDialogue..freeDialogueEnd and every verified script
// pointer reference is repointed. Safe to combine in any order with all other ROM patches.
func PatchTeamDialogues(rom []byte, side string) error {
	if len(rom) < 0xC0 {
		return ErrNoDialoguePatch
	}
	rev := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
	var key string
	switch {
	case rev == "AXVE2" && side == "aqua": // Ruby's Pibs fight for Aqua, Sapphire's for Magma (canon sides)
		key = rev
	case rev == "AXPE2" && side == "magma":
		key = rev
	case rev == "BPEE0":
		if side != "aqua" && side != "magma" {
			return ErrNoDialoguePatch
		}
		key = "BPEE0:" + side
	default:
		return ErrNoDialoguePatch
	}
	entries, ok := dialogueTables[key]
	if !ok || len(entries) == 0 {
		return ErrNoDialoguePatch
	}
	if len(rom) < freeDialogueEnd-romBase {
		return errors.New("dialogue: ROM shorter than freeDialogue")
	}

	cur := uint32(freeDialogue)
	for i, e := range entries {
		addr, err := parseHexU32(e.Addr)
		if err != nil {
			return fmt.Errorf("dialogue[%d] addr %q: %w", i, e.Addr, err)
		}
		head, err := hex.DecodeString(e.Head)
		if err != nil || len(head) == 0 {
			return fmt.Errorf("dialogue[%d] %s: invalid head hex", i, e.Addr)
		}
		off := int(addr - romBase)
		if off < 0 || off+len(head) > len(rom) {
			return fmt.Errorf("dialogue[%d] %s: out of range", i, e.Addr)
		}
		if !bytes.Equal(rom[off:off+len(head)], head) {
			return fmt.Errorf("dialogue[%d] %s: original prefix mismatch", i, e.Addr)
		}
		endIdx := bytes.IndexByte(rom[off:], 0xFF)
		if endIdx < 0 || endIdx > 2048 {
			return fmt.Errorf("dialogue[%d] %s: missing EOS terminator", i, e.Addr)
		}
		origLen := endIdx + 1

		// Verify all pointer sites before writing anything.
		refs := make([]uint32, len(e.Refs))
		for j, rs := range e.Refs {
			ra, err := parseHexU32(rs)
			if err != nil {
				return fmt.Errorf("dialogue[%d] %s ref[%d]: %w", i, e.Addr, j, err)
			}
			roff := int(ra - romBase)
			if roff < 0 || roff+4 > len(rom) {
				return fmt.Errorf("dialogue[%d] %s ref %s: out of range", i, e.Addr, rs)
			}
			if got := binary.LittleEndian.Uint32(rom[roff:]); got != addr {
				return fmt.Errorf("dialogue[%d] %s ref %s: got 0x%08X, want 0x%08X", i, e.Addr, rs, got, addr)
			}
			refs[j] = ra
		}

		enc, err := encodeDialogueText(wrapDialogue(e.Text, dialogueLineMax))
		if err != nil {
			return fmt.Errorf("dialogue[%d] %s: %w", i, e.Addr, err)
		}

		if len(enc) <= origLen {
			copy(rom[off:], enc)
			for k := len(enc); k < origLen; k++ {
				rom[off+k] = 0xFF
			}
			continue
		}

		// Relocate into freeDialogue..freeDialogueEnd and repoint every verified reference.
		if len(refs) == 0 {
			return fmt.Errorf("dialogue[%d] %s: needs relocation (%d > %d) but has no refs", i, e.Addr, len(enc), origLen)
		}
		newAddr := (cur + 3) &^ 3
		newEnd := newAddr + uint32(len(enc))
		if newEnd > freeDialogueEnd {
			return fmt.Errorf("dialogue: out of free ROM space at %s (need 0x%X > 0x%X)", e.Addr, newEnd, freeDialogueEnd)
		}
		newOff := int(newAddr - romBase)
		for k := range len(enc) {
			if rom[newOff+k] != 0xFF {
				return fmt.Errorf("dialogue: free space at 0x%08X is not 0xFF (0x%02X)", newAddr+uint32(k), rom[newOff+k])
			}
		}
		copy(rom[newOff:], enc)
		cur = newEnd
		for _, ra := range refs {
			binary.LittleEndian.PutUint32(rom[ra-romBase:], newAddr)
		}
	}
	return nil
}

func parseHexU32(s string) (uint32, error) {
	v, err := strconv.ParseUint(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X"), 16, 32)
	return uint32(v), err
}

// wrapDialogue converts plain UTF-8 dialogue text (paragraphs separated by "\n\n") into Gen 3
// dialogue line breaks: "\p" (0xFB) between pages, "\n" (0xFE) after line 1 of a page, and "\l"
// (0xFA) before line 3+ of the same page, wrapping every line to at most maxCols display chars.
func wrapDialogue(s string, maxCols int) string {
	pages := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n")
	var outPages []string
	for _, page := range pages {
		page = strings.TrimSpace(page)
		if page == "" {
			continue
		}
		// Respect intentional single newlines while wrapping any long line.
		var lines []string
		for _, rawLine := range strings.Split(page, "\n") {
			rawLine = strings.TrimSpace(rawLine)
			if rawLine == "" {
				continue
			}
			words := strings.Fields(rawLine)
			cur := ""
			curW := 0
			for _, w := range words {
				ww := displayWidth(w)
				if cur == "" {
					cur = w
					curW = ww
				} else if curW+1+ww <= maxCols {
					cur += " " + w
					curW += 1 + ww
				} else {
					lines = append(lines, cur)
					cur = w
					curW = ww
				}
			}
			if cur != "" {
				lines = append(lines, cur)
			}
		}
		if len(lines) == 0 {
			continue
		}
		var pb strings.Builder
		for idx, ln := range lines {
			switch idx {
			case 0:
				pb.WriteString(ln)
			case 1:
				pb.WriteByte('\n') // 0xFE
				pb.WriteString(ln)
			default:
				pb.WriteString(`\l`) // 0xFA
				pb.WriteString(ln)
			}
		}
		outPages = append(outPages, pb.String())
	}
	return strings.Join(outPages, `\p`)
}

// displayWidth estimates rendered Gen 3 character count, accounting for placeholder expansion.
func displayWidth(s string) int {
	w := 0
	for i := 0; i < len(s); {
		if s[i] == '{' {
			if end := strings.IndexByte(s[i:], '}'); end > 0 {
				tok := s[i : i+end+1]
				switch {
				case tok == "{PLAYER}" || tok == "{RIVAL}":
					w += 7
				case tok == "{KUN}":
					w += 0
				case strings.HasPrefix(tok, "{STR_VAR_"):
					w += 10
				case strings.HasPrefix(tok, "{PAUSE") || strings.HasPrefix(tok, "{PLAY_"):
					w += 0
				default:
					w += 6
				}
				i += end + 1
				continue
			}
		}
		if strings.HasPrefix(s[i:], "...") {
			w += 2
			i += 3
			continue
		}
		_, sz := utf8.DecodeRuneInString(s[i:])
		w++
		i += sz
	}
	return w
}

var dialoguePlaceholders = map[string][]byte{
	"{PLAYER}":            {0xFD, 0x01},
	"{STR_VAR_1}":         {0xFD, 0x02},
	"{STR_VAR_2}":         {0xFD, 0x03},
	"{STR_VAR_3}":         {0xFD, 0x04},
	"{KUN}":               {0xFD, 0x05},
	"{RIVAL}":             {0xFD, 0x06},
	"{VERSION}":           {0xFD, 0x07},
	"{PAUSE_UNTIL_PRESS}": {0xFC, 0x09},
}

var dialogueChars = map[rune]byte{
	' ': 0x00, 'é': 0x1B, '&': 0x2D, '+': 0x2E, '=': 0x35,
	'%': 0x5B, '(': 0x5C, ')': 0x5D,
	'!': 0xAB, '?': 0xAC, '.': 0xAD, '-': 0xAE, '…': 0xB0,
	'“': 0xB1, '”': 0xB2, '‘': 0xB3, '’': 0xB4, '\'': 0xB4,
	'♂': 0xB5, '♀': 0xB6, '¥': 0xB7, ',': 0xB8, '×': 0xB9, '/': 0xBA,
	':': 0xF0,
}

// encodeDialogueText encodes wrapped dialogue text (with \n, \l, \p and Gen 3 placeholders) into
// Gen 3's 0xFF-terminated byte stream. Plain ASCII double quotes alternate smart open/close quotes.
func encodeDialogueText(s string) ([]byte, error) {
	var out []byte
	openQuote := true
	for i := 0; i < len(s); {
		switch {
		case s[i] == '\\' && i+1 < len(s) && s[i+1] == 'l':
			out = append(out, 0xFA)
			i += 2
		case s[i] == '\\' && i+1 < len(s) && s[i+1] == 'p':
			out = append(out, 0xFB)
			i += 2
		case s[i] == '\n':
			out = append(out, 0xFE)
			i++
		case strings.HasPrefix(s[i:], "..."):
			out = append(out, 0xB0)
			i += 3
		case s[i] == '"':
			if openQuote {
				out = append(out, 0xB1)
			} else {
				out = append(out, 0xB2)
			}
			openQuote = !openQuote
			i++
		case s[i] == '{':
			end := strings.IndexByte(s[i:], '}')
			if end < 0 {
				return nil, fmt.Errorf("unclosed placeholder in %q", s)
			}
			tok := s[i : i+end+1]
			if b, ok := dialoguePlaceholders[tok]; ok {
				out = append(out, b...)
			} else if strings.HasPrefix(tok, "{PAUSE ") {
				n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(tok, "{PAUSE "), "}"))
				if err != nil || n < 0 || n > 255 {
					return nil, fmt.Errorf("bad PAUSE token %q", tok)
				}
				out = append(out, 0xFC, 0x08, byte(n))
			} else {
				return nil, fmt.Errorf("unsupported placeholder %q", tok)
			}
			i += end + 1
		case s[i] >= 'A' && s[i] <= 'Z':
			out = append(out, 0xBB+s[i]-'A')
			i++
		case s[i] >= 'a' && s[i] <= 'z':
			out = append(out, 0xD5+s[i]-'a')
			i++
		case s[i] >= '0' && s[i] <= '9':
			out = append(out, 0xA1+s[i]-'0')
			i++
		default:
			r, sz := utf8.DecodeRuneInString(s[i:])
			b, ok := dialogueChars[r]
			if !ok {
				return nil, fmt.Errorf("unsupported char %q (U+%04X) in %q", r, r, s)
			}
			out = append(out, b)
			i += sz
		}
	}
	return append(out, 0xFF), nil
}
