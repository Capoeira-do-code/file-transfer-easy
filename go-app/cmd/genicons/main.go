// Command genicons renders every icon the app ships from one vector
// definition, so the mark stays identical across the dock, the tray, the
// Windows .ico and the macOS .icns.
//
// Run it from the go-app directory:
//
//	go run ./cmd/genicons
//
// Shapes are described in a resolution-independent 0..1 space and rasterised
// with 4x supersampling, which keeps the edges clean at every size without
// pulling in a rasteriser dependency.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// supersample is the linear oversampling factor used for anti-aliasing.
const supersample = 4

// shape reports whether a point in the unit square is inside the mark.
type shape func(x, y float64) bool

// ---------------------------------------------------------------- primitives

func roundedRect(x0, y0, x1, y1, radius float64) shape {
	return func(x, y float64) bool {
		if x < x0 || x > x1 || y < y0 || y > y1 {
			return false
		}
		// Only the four corner boxes need the distance test.
		cx, cy := x, y
		switch {
		case x < x0+radius:
			cx = x0 + radius
		case x > x1-radius:
			cx = x1 - radius
		default:
			return true
		}
		switch {
		case y < y0+radius:
			cy = y0 + radius
		case y > y1-radius:
			cy = y1 - radius
		default:
			return true
		}
		return math.Hypot(x-cx, y-cy) <= radius
	}
}

// Two opposing strokes, matching the 32-unit mark in both webviews.
// The round caps keep the tips legible at tray sizes.
func glyph() shape {
	return func(x, y float64) bool {
		x, y = 32*x, 32*y
		if y > 16 {
			x, y = 32-x, 32-y
		}
		dx := x - math.Max(7, math.Min(24, x))
		dy := y - 12
		if dx*dx+dy*dy <= 1.6*1.6 {
			return true
		}
		t := math.Max(0, math.Min(5, (x-19+y-7)/2))
		dx, dy = x-19-t, y-7-t
		return dx*dx+dy*dy <= 1.6*1.6
	}
}

// A little extra light on the upper edge makes the mark distinct in the Dock.
func tint(y float64) color.RGBA {
	top := color.RGBA{R: 0x49, G: 0x83, B: 0xff, A: 0xff}
	bottom := color.RGBA{R: 0x17, G: 0x47, B: 0xd5, A: 0xff}
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*y) }
	return color.RGBA{
		R: mix(top.R, bottom.R),
		G: mix(top.G, bottom.G),
		B: mix(top.B, bottom.B),
		A: 0xff,
	}
}

// A smaller inset keeps Windows notification-area and Linux launcher
// icons recognisable even on a 16 px canvas. The Dock uses Apple's larger
// optical margin and a subtle edge to separate it from the wallpaper.
func renderApp(size int) *image.RGBA { return renderPlate(size, 0.04) }

func renderPlate(size int, inset float64) *image.RGBA {
	scale := 1 - inset*2
	plate := roundedRect(0, 0, 1, 1, 0.226)
	inner := roundedRect(0.006, 0.009, 0.994, 0.995, 0.22)
	mark := glyph()
	return render(size, func(x, y float64) (color.RGBA, float64) {
		x, y = (x-inset)/scale, (y-inset)/scale
		if !plate(x, y) {
			return color.RGBA{}, 0
		}
		if mark(x, y) {
			return color.RGBA{R: 255, G: 255, B: 255, A: 255}, 1
		}
		base := tint(y)
		if size < 48 {
			return base, 1
		}
		// Top-left highlight, bevel and a short shadow under each stroke.
		light := .10 * math.Max(0, 1-x-y)
		if !inner(x, y) {
			light += .26 - .44*y
		}
		if mark(x, y-0.012) {
			light -= .16
		}
		channel := func(c uint8) uint8 {
			if light < 0 {
				return uint8(float64(c) * (1 + light))
			}
			return uint8(float64(c) + (255-float64(c))*light)
		}
		return color.RGBA{R: channel(base.R), G: channel(base.G), B: channel(base.B), A: 255}, 1
	})
}

// renderGlyph draws the bare mark in a single colour, for tray icons.
func renderGlyph(size int, fill color.RGBA) *image.RGBA {
	mark := glyph()
	// Slightly enlarge the bare arrows in the tray.
	const scale = 1.14

	return render(size, func(x, y float64) (color.RGBA, float64) {
		gx := (x-0.5)/scale + 0.5
		gy := (y-0.5)/scale + 0.5
		if gx < 0 || gx > 1 || gy < 0 || gy > 1 || !mark(gx, gy) {
			return color.RGBA{}, 0
		}
		return fill, 1
	})
}

// render rasterises a paint function with supersampled coverage.
func render(size int, paint func(x, y float64) (color.RGBA, float64)) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	samples := supersample * supersample

	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, coverage float64

			for sy := 0; sy < supersample; sy++ {
				for sx := 0; sx < supersample; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/supersample) / float64(size)
					y := (float64(py) + (float64(sy)+0.5)/supersample) / float64(size)

					c, alpha := paint(x, y)
					if alpha <= 0 {
						continue
					}
					r += float64(c.R) * alpha
					g += float64(c.G) * alpha
					b += float64(c.B) * alpha
					coverage += alpha
				}
			}

			if coverage == 0 {
				continue
			}
			// Premultiplied alpha: the accumulated colour is already weighted
			// by coverage, so it only needs scaling by the sample count.
			img.SetRGBA(px, py, color.RGBA{
				R: uint8(math.Round(r / float64(samples))),
				G: uint8(math.Round(g / float64(samples))),
				B: uint8(math.Round(b / float64(samples))),
				A: uint8(math.Round(coverage / float64(samples) * 255)),
			})
		}
	}
	return img
}

// ---------------------------------------------------------------------- output

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	return encoder.Encode(file, img)
}

// writeICO packs several sizes into a Windows .ico. Entries are stored as PNG,
// which every Windows version since Vista reads natively.
func writeICO(path string, sizes []int, render func(int) *image.RGBA) error {
	type entry struct {
		size int
		data []byte
	}

	entries := make([]entry, 0, len(sizes))
	for _, size := range sizes {
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, render(size)); err != nil {
			return err
		}
		entries = append(entries, entry{size: size, data: buffer.Bytes()})
	}

	var out bytes.Buffer
	// ICONDIR: reserved, type 1 (icon), image count.
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(len(entries)))

	// Directory entries are fixed width, so the first image starts right after.
	offset := 6 + 16*len(entries)
	for _, e := range entries {
		dimension := byte(e.size)
		if e.size >= 256 {
			// 0 means 256 in the ICO format.
			dimension = 0
		}
		out.WriteByte(dimension)                                     // width
		out.WriteByte(dimension)                                     // height
		out.WriteByte(0)                                             // palette size
		out.WriteByte(0)                                             // reserved
		binary.Write(&out, binary.LittleEndian, uint16(1))           // colour planes
		binary.Write(&out, binary.LittleEndian, uint16(32))          // bits per pixel
		binary.Write(&out, binary.LittleEndian, uint32(len(e.data))) // size
		binary.Write(&out, binary.LittleEndian, uint32(offset))      // offset
		offset += len(e.data)
	}
	for _, e := range entries {
		out.Write(e.data)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

func main() {
	const dir = "build/icons"

	black := color.RGBA{R: 0, G: 0, B: 0, A: 0xff}

	steps := []struct {
		name string
		run  func() error
	}{
		{"appicon.png", func() error {
			return writePNG(filepath.Join(dir, "appicon.png"), renderApp(1024))
		}},
		{"tray-template.png", func() error {
			// macOS template icons are pure black plus alpha; the system
			// recolours them for light and dark menu bars.
			return writePNG(filepath.Join(dir, "tray-template.png"), renderGlyph(44, black))
		}},
		{"tray.png", func() error {
			// Keep contrast on both light and dark taskbars.
			return writePNG(filepath.Join(dir, "tray.png"), renderApp(32))
		}},
		{"icon.ico", func() error {
			return writeICO(filepath.Join(dir, "icon.ico"),
				[]int{16, 24, 32, 48, 64, 128, 256}, renderApp)
		}},
	}

	// The .icns members are written as loose files; the macOS build script
	// folds them into an iconset with iconutil.
	for _, size := range []int{16, 32, 64, 128, 256, 512, 1024} {
		steps = append(steps, struct {
			name string
			run  func() error
		}{
			name: fmt.Sprintf("iconset/icon_%d.png", size),
			run: func() error {
				return writePNG(filepath.Join(dir, "iconset", fmt.Sprintf("icon_%d.png", size)), renderPlate(size, .10))
			},
		})
	}

	for _, step := range steps {
		if err := step.run(); err != nil {
			fmt.Fprintf(os.Stderr, "fallo al generar %s: %v\n", step.name, err)
			os.Exit(1)
		}
		fmt.Println("generado", filepath.Join(dir, step.name))
	}
}
