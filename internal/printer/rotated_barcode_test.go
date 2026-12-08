package printer

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	zpl "github.com/StirlingMarketingGroup/go-zpl"
)

// The Plex QC retain label prints its Code 128 with ^BCR: ^BY3, 64 dots high,
// "T140554" in subset B is 112 modules, so the bars fill x 136..200 and run
// down from y 108 for 336 dots, next to the ^A0R text.
func TestPlexQCRetainBarcodeIsRotated(t *testing.T) {
	data, err := os.ReadFile("testdata/plex-qc-retain.zpl")
	if err != nil {
		t.Fatal(err)
	}
	out, err := Render(data, zpl.DPI203)
	if err != nil || len(out.Images) != 1 {
		t.Fatalf("render: %d labels, %v", len(out.Images), err)
	}
	if p := os.Getenv("WRITE_RENDER"); p != "" {
		if err := os.WriteFile(p, out.Images[0], 0o644); err != nil {
			t.Fatal(err)
		}
	}
	img, err := png.Decode(bytes.NewReader(out.Images[0]))
	if err != nil {
		t.Fatal(err)
	}
	ink := func(x, y int) bool { r, _, _, _ := img.At(x, y).RGBA(); return r < 0x8000 }

	var bars, spaces int
	for y := 108; y < 108+336; y++ {
		// A bar or a space spans the full 64 dots across.
		first := ink(136, y)
		for x := 136; x < 200; x++ {
			if ink(x, y) != first {
				t.Fatalf("row %d is not a uniform bar/space across x 136..200", y)
			}
		}
		if first {
			bars++
		} else {
			spaces++
		}
	}
	if bars == 0 || spaces == 0 {
		t.Fatalf("no bar pattern: %d ink rows, %d blank rows", bars, spaces)
	}
	// The symbol starts with a 2-module bar (6 dots) and ends with one.
	for y := 108; y < 114; y++ {
		if !ink(150, y) {
			t.Fatalf("start bar missing at row %d", y)
		}
	}
	for y := 108 + 336 - 6; y < 108+336; y++ {
		if !ink(150, y) {
			t.Fatalf("stop bar missing at row %d", y)
		}
	}
	// Nothing sits outside the symbol's box, below it or beside it.
	for y := 108 + 336; y < 108+336+10; y++ {
		for x := 136; x < 200; x++ {
			if ink(x, y) {
				t.Fatalf("ink after the symbol at %d,%d", x, y)
			}
		}
	}
}
