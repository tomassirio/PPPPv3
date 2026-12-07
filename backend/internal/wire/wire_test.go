package wire

import (
	"bytes"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	var b bytes.Buffer
	_ = Write(&b, Keys, []byte{1, 0})
	_ = Write(&b, SaveState, nil)
	if k, p, err := Read(&b); err != nil || k != Keys || !bytes.Equal(p, []byte{1, 0}) {
		t.Fatalf("first = %c %v %v", k, p, err)
	}
	if k, p, err := Read(&b); err != nil || k != SaveState || len(p) != 0 {
		t.Fatalf("second = %c %v %v", k, p, err)
	}
	if _, _, err := Read(bytes.NewReader([]byte{'V', 0xff, 0xff, 0xff, 0xff})); err == nil {
		t.Fatal("huge length accepted")
	}
}

func TestPack(t *testing.T) {
	k, pib, p, err := Unpack(Pack(Video, 42, []byte("frame")))
	if err != nil || k != Video || pib != 42 || string(p) != "frame" {
		t.Fatalf("= %c %d %q %v", k, pib, p, err)
	}
	if _, _, _, err := Unpack([]byte{'V', 1}); err == nil {
		t.Fatal("short message accepted")
	}
}
