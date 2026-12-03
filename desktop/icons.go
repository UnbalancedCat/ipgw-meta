package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"
)

//go:embed assets/logo.png
var onlineLogoPNG []byte

//go:embed assets/logo-offline.png
var offlineLogoPNG []byte

type trayIconState int

const (
	trayIconOffline trayIconState = iota
	trayIconOnline
	trayIconAlert
)

// appIconPNG returns a clean, premultiplied-alpha resampled 128x128 PNG of the
// repository logo with transparent RGB zeroed out so Windows titlebars and
// taskbars render zero white edge fringe on dark surfaces.
func appIconPNG() []byte {
	src, err := png.Decode(bytes.NewReader(onlineLogoPNG))
	if err != nil {
		return onlineLogoPNG
	}
	dst := renderFittedLogo(src, 128, 6, false)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return onlineLogoPNG
	}
	return buf.Bytes()
}

// renderTrayIconPNG crops transparent padding so the hexagon matches standard
// OS tray icon optical size (64x64):
//   - Online: full-color IPGW-Meta rainbow hexagon
//   - Offline: classic neucn/ipgw monochrome hexagon (lightened slightly for dark taskbars)
//   - Alert: amber-tinted hexagon for keep-alive warnings
func renderTrayIconPNG(state trayIconState) []byte {
	raw := onlineLogoPNG
	if state == trayIconOffline || state == trayIconAlert {
		raw = offlineLogoPNG
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw
	}

	const size = 64
	dst := renderFittedLogo(src, size, 2, state == trayIconAlert)

	// Lift the dark charcoal offline icon slightly so it stays legible on both
	// dark and light Windows/macOS/Linux taskbars while preserving the white cutout.
	if state == trayIconOffline {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				c := dst.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				// Map dark charcoal (~74) up to balanced slate gray (~148) while
				// keeping the white inner Y cutout crisp white (~255).
				lift := func(v uint8) uint8 {
					f := float64(v) / 255.0
					out := 0.56 + f*0.44
					if f > 0.75 {
						out = f
					}
					if out > 1 {
						out = 1
					}
					return uint8(math.Round(out * 255))
				}
				dst.SetNRGBA(x, y, color.NRGBA{
					R: lift(c.R),
					G: lift(c.G),
					B: lift(c.B),
					A: c.A,
				})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return raw
	}
	return buf.Bytes()
}

// renderFittedLogo trims transparent borders, preserves aspect ratio centered
// inside a size x size canvas with `pad` pixels margin, and uses premultiplied
// alpha bilinear interpolation to eliminate white halo artifacts.
func renderFittedLogo(src image.Image, size, pad int, tintAmber bool) *image.NRGBA {
	crop := opaqueBounds(src)
	cw, ch := crop.Dx(), crop.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	if cw <= 0 || ch <= 0 {
		return dst
	}

	avail := float64(size - pad*2)
	scale := avail / float64(maxInt(cw, ch))
	tw := float64(cw) * scale
	th := float64(ch) * scale
	ox := (float64(size) - tw) / 2.0
	oy := (float64(size) - th) / 2.0

	for y := 0; y < size; y++ {
		fy := (float64(y)+0.5-oy)/scale - 0.5
		if fy < -0.5 || fy > float64(ch)-0.5 {
			continue
		}
		y0 := clampInt(int(math.Floor(fy)), 0, ch-1)
		y1 := clampInt(y0+1, 0, ch-1)
		wy := clampFloat(fy-float64(y0), 0, 1)

		for x := 0; x < size; x++ {
			fx := (float64(x)+0.5-ox)/scale - 0.5
			if fx < -0.5 || fx > float64(cw)-0.5 {
				continue
			}
			x0 := clampInt(int(math.Floor(fx)), 0, cw-1)
			x1 := clampInt(x0+1, 0, cw-1)
			wx := clampFloat(fx-float64(x0), 0, 1)

			c00 := toNRGBA(src.At(crop.Min.X+x0, crop.Min.Y+y0))
			c10 := toNRGBA(src.At(crop.Min.X+x1, crop.Min.Y+y0))
			c01 := toNRGBA(src.At(crop.Min.X+x0, crop.Min.Y+y1))
			c11 := toNRGBA(src.At(crop.Min.X+x1, crop.Min.Y+y1))

			// Premultiplied-alpha bilinear interpolation avoids mixing transparent
			// white RGB into dark edges.
			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy

			a00, a10, a01, a11 := float64(c00.A)/255.0, float64(c10.A)/255.0, float64(c01.A)/255.0, float64(c11.A)/255.0
			outA := a00*w00 + a10*w10 + a01*w01 + a11*w11
			if outA < 1.0/510.0 {
				continue
			}

			pr := float64(c00.R)*a00*w00 + float64(c10.R)*a10*w10 + float64(c01.R)*a01*w01 + float64(c11.R)*a11*w11
			pg := float64(c00.G)*a00*w00 + float64(c10.G)*a10*w10 + float64(c01.G)*a01*w01 + float64(c11.G)*a11*w11
			pb := float64(c00.B)*a00*w00 + float64(c10.B)*a10*w10 + float64(c01.B)*a01*w01 + float64(c11.B)*a11*w11

			r := clampFloat(pr/outA, 0, 255)
			g := clampFloat(pg/outA, 0, 255)
			b := clampFloat(pb/outA, 0, 255)

			if tintAmber {
				lum := (0.299*r + 0.587*g + 0.114*b) / 255.0
				if lum < 0.75 {
					r, g, b = 245, 158, 11 // amber-500 body
				}
			}

			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r)),
				G: uint8(math.Round(g)),
				B: uint8(math.Round(b)),
				A: uint8(math.Round(clampFloat(outA*255.0, 0, 255))),
			})
		}
	}
	return dst
}

func opaqueBounds(src image.Image) image.Rectangle {
	b := src.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if toNRGBA(src.At(x, y)).A > 16 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return b
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func toNRGBA(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
