package render

import (
	"image"
	"testing"
)

// Code 128 "A" in subset B is start B, "A", check, stop: 46 modules, so 92
// dots wide at ^BY2. Its first bar is the 2-module bar of the start symbol and
// its last bar is the 2-module bar that ends the stop pattern.
const (
	obFX, obFY = 150, 150
	obW, obH   = 92, 40
)

func orientedBarcode(t *testing.T, prefix, bc string) image.Image {
	t.Helper()
	return renderOne(t, "^XA^PW400^LL400"+prefix+"^BY2,3,40^FO150,150"+bc+"^FDA^FS^XZ")
}

func inkBounds(img image.Image) image.Rectangle {
	var r image.Rectangle
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if isInk(img, x, y) {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func TestCode128Orientation(t *testing.T) {
	cases := []struct {
		orient string
		bounds image.Rectangle
		// first and last bar of the symbol, as the 2-dot-wide rectangles
		first, last image.Rectangle
	}{
		// N: left to right.
		{"N", image.Rect(obFX, obFY, obFX+obW, obFY+obH),
			image.Rect(obFX, obFY, obFX+2, obFY+obH),
			image.Rect(obFX+obW-2, obFY, obFX+obW, obFY+obH)},
		// R: 90° clockwise, the symbol reads top to bottom.
		{"R", image.Rect(obFX, obFY, obFX+obH, obFY+obW),
			image.Rect(obFX, obFY, obFX+obH, obFY+2),
			image.Rect(obFX, obFY+obW-2, obFX+obH, obFY+obW)},
		// I: upside down, the symbol reads right to left.
		{"I", image.Rect(obFX, obFY, obFX+obW, obFY+obH),
			image.Rect(obFX+obW-2, obFY, obFX+obW, obFY+obH),
			image.Rect(obFX, obFY, obFX+2, obFY+obH)},
		// B: 270° clockwise, the symbol reads bottom to top.
		{"B", image.Rect(obFX, obFY, obFX+obH, obFY+obW),
			image.Rect(obFX, obFY+obW-2, obFX+obH, obFY+obW),
			image.Rect(obFX, obFY, obFX+obH, obFY+2)},
	}
	for _, tc := range cases {
		t.Run(tc.orient, func(t *testing.T) {
			img := orientedBarcode(t, "", "^BC"+tc.orient+","+"40,N,N,N,N")
			if got := inkBounds(img); got != tc.bounds {
				t.Errorf("ink bounds %v, want %v", got, tc.bounds)
			}
			for name, r := range map[string]image.Rectangle{"first": tc.first, "last": tc.last} {
				for y := r.Min.Y; y < r.Max.Y; y++ {
					for x := r.Min.X; x < r.Max.X; x++ {
						if !isInk(img, x, y) {
							t.Fatalf("%s bar: no ink at %d,%d", name, x, y)
						}
					}
				}
			}
		})
	}
}

// Every orientation is the flat symbol, interpretation line included, turned
// about the bars' top-left corner, with the bars' bounding box then moved
// back to ^FO.
func TestCode128OrientationTurnsWholeSymbol(t *testing.T) {
	for _, interp := range []string{"Y,N", "Y,Y"} {
		flat := orientedBarcode(t, "", "^BCN,40,"+interp+",N,N")
		src := func(x, y int) bool {
			return image.Pt(x, y).In(flat.Bounds()) && isInk(flat, x, y)
		}
		for _, orient := range []string{"R", "I", "B"} {
			img := orientedBarcode(t, "", "^BC"+orient+",40,"+interp+",N,N")
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					var px, py int // flat pixel relative to ^FO
					switch orient {
					case "R":
						px, py = y-obFY, obFX+obH-1-x
					case "I":
						px, py = obFX+obW-1-x, obFY+obH-1-y
					case "B":
						px, py = obFY+obW-1-y, x-obFX
					}
					if want := src(obFX+px, obFY+py); isInk(img, x, y) != want {
						t.Fatalf("interp %s, ^BC%s: pixel %d,%d ink=%v, want %v", interp, orient, x, y, !want, want)
					}
				}
			}
		}
	}
}

// An omitted orientation takes the ^FW default; an explicit one overrides it.
func TestBarcodeOrientationFollowsFieldDirection(t *testing.T) {
	same := func(a, b image.Image) bool {
		return a.Bounds() == b.Bounds() && func() bool {
			for y := 0; y < a.Bounds().Dy(); y++ {
				for x := 0; x < a.Bounds().Dx(); x++ {
					if isInk(a, x, y) != isInk(b, x, y) {
						return false
					}
				}
			}
			return true
		}()
	}
	for _, o := range []string{"R", "I", "B"} {
		def := orientedBarcode(t, "^FW"+o, "^BC,40,N,N,N,N")
		explicit := orientedBarcode(t, "", "^BC"+o+",40,N,N,N,N")
		if !same(def, explicit) {
			t.Errorf("^FW%s with ^BC default differs from ^BC%s", o, o)
		}
	}
	if !same(orientedBarcode(t, "^FWR", "^BCN,40,N,N,N,N"), orientedBarcode(t, "", "^BCN,40,N,N,N,N")) {
		t.Error("explicit ^BCN should override ^FWR")
	}
	if inkBounds(orientedBarcode(t, "", "^BC,40,N,N,N,N")) != image.Rect(obFX, obFY, obFX+obW, obFY+obH) {
		t.Error("^BC without ^FW should be normal")
	}
}

// PDF417 already rotated its image; it follows ^FW too. It is not square, so
// a rotation swaps its width and height.
func TestPDF417FollowsFieldDirection(t *testing.T) {
	render := func(prefix, b7 string) image.Rectangle {
		return inkBounds(renderOne(t, "^XA^PW400^LL400"+prefix+"^BY2^FO150,150"+b7+"^FDHELLO WORLD^FS^XZ"))
	}
	n := render("", "^B7N,6,2")
	if n.Dx() <= n.Dy() {
		t.Fatalf("test needs a wide symbol, got %v", n)
	}
	for _, o := range []string{"R", "B"} {
		if r := render("^FW"+o, "^B7,6,2"); r.Min != n.Min || r.Dx() != n.Dy() || r.Dy() != n.Dx() {
			t.Errorf("^FW%s ^B7 bounds %v, normal %v", o, r, n)
		}
	}
}
