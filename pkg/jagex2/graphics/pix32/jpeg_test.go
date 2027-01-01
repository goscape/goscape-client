package pix32

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"strings"
	"testing"
)

// TestDecodeJPEG_JavaRef compares the pixels of a JPEG like title.dat with those
// that Java's Pix32 takes from it, by the CRC-32 of each row
// (tools/javaref/followup/TitleJpeg.java).
func TestDecodeJPEG_JavaRef(t *testing.T) {
	data, err := os.ReadFile("testdata/javaref_title.jpg")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/javaref_title.txt")
	if err != nil {
		t.Fatal(err)
	}
	p, err := decodeJPEG(data)
	if err != nil {
		t.Fatal(err)
	}
	if p.Wi != 75 || p.Hi != 53 || p.OWi != 75 || p.OHi != 53 {
		t.Fatalf("the picture is %dx%d of %dx%d, want 75x53", p.Wi, p.Hi, p.OWi, p.OHi)
	}
	for y, want := range strings.Fields(string(want)) {
		var row []byte
		for _, v := range p.Pixels[y*p.Wi : (y+1)*p.Wi] {
			row = binary.BigEndian.AppendUint32(row, uint32(v))
		}
		if got := fmt.Sprintf("%08x", crc32.ChecksumIEEE(row)); got != want {
			t.Errorf("row %d: %s, Java %s", y, got, want)
		}
	}
}

// TestDecodeJPEG_Broken: whatever a server sends as its title, the client goes on.
func TestDecodeJPEG_Broken(t *testing.T) {
	data, err := os.ReadFile("testdata/javaref_title.jpg")
	if err != nil {
		t.Fatal(err)
	}
	for n := range len(data) - 2 {
		if p, err := decodeJPEG(data[:n]); err == nil {
			t.Fatalf("the first %d bytes of %d are a picture of %dx%d", n, len(data), p.Wi, p.Hi)
		}
	}
	for i := range data {
		broken := append([]byte(nil), data...)
		broken[i] ^= 0xFF
		_, _ = decodeJPEG(broken) // must not panic
	}
}

// TestHugeJPEG: a picture that says it is huge is broken, and nothing is
// allocated for it.
func TestHugeJPEG(t *testing.T) {
	huge := append([]byte{0xFF, 0xD8, 0xFF, 0xC0, 0, 17, 8, 0xFF, 0xFF, 0xFF, 0xFF, 3}, 1, 0x22, 0, 2, 0x11, 1, 3, 0x11, 1)
	allocated := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			if p := NewPix322(huge); p.Wi != 0 || len(p.Pixels) != 0 {
				b.Fatal("a picture came of it")
			}
		}
	}).AllocedBytesPerOp()
	if allocated > 1<<20 {
		t.Errorf("%d bytes were allocated", allocated)
	}
}
