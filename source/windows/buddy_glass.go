package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

//go:embed buddy.png
var buddyArt []byte
var buddyPortrait, _ = png.Decode(bytes.NewReader(buddyArt))

func buddyClamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }
func buddyDistance(x, y, l, t, r, b, rad float64) float64 {
	qx := math.Abs(x-(l+r)/2) - (r-l)/2 + rad
	qy := math.Abs(y-(t+b)/2) - (b-t)/2 + rad
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rad
}
func buddyGlass(width, height int, scale float64, dark bool) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, width, height))
	w, h := float64(width)/scale, float64(height)/scale
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			px, py := (float64(x)+.5)/scale, (float64(y)+.5)/scale
			sd := buddyDistance(px, py, 43, 9, w-9, h-12, 25)
			shadow := buddyDistance(px, py, 43, 14, w-9, h-7, 25)
			a := uint8(40 * math.Exp(-math.Pow(math.Max(0, shadow)/5, 2)))
			if shadow > 12 {
				a = 0
			}
			im.Set(x, y, color.NRGBA{0, 0, 0, a})
			cov := buddyClamp(.5 - sd*scale)
			if cov == 0 {
				continue
			}
			v := buddyClamp(py / h)
			sheen := buddyClamp(1 - math.Abs(sd+.7))
			var r, g, b float64
			if dark {
				r = 43 - 15*v
				g = 53 - 17*v
				b = 70 - 22*v
				r += 45 * sheen
				g += 45 * sheen
				b += 45 * sheen
			} else {
				r = 255 - 17*v
				g = 255 - 12*v
				b = 255 - 5*v
				r += (255 - r) * sheen
				g += (255 - g) * sheen
				b += (255 - b) * sheen
			}
			alpha := uint8(cov * (237 + 13*sheen))
			draw.Draw(im, image.Rect(x, y, x+1, y+1), &image.Uniform{color.NRGBA{uint8(r), uint8(g), uint8(b), alpha}}, image.Point{}, draw.Over)
		}
	}
	if buddyPortrait != nil {
		src := buddyPortrait.Bounds()
		ph := int(108 * scale)
		pw := ph * src.Dx() / src.Dy()
		resized := image.NewRGBA(image.Rect(0, 0, pw, ph))
		// Area is intentionally small; bilinear interpolation keeps the alpha edge soft.
		for y := 0; y < ph; y++ {
			for x := 0; x < pw; x++ {
				fx := (float64(x)+.5)*float64(src.Dx())/float64(pw) - .5
				fy := (float64(y)+.5)*float64(src.Dy())/float64(ph) - .5
				fx = math.Max(0, math.Min(float64(src.Dx()-1), fx))
				fy = math.Max(0, math.Min(float64(src.Dy()-1), fy))
				ix, iy := int(fx), int(fy)
				dx, dy := fx-float64(ix), fy-float64(iy)
				jx, jy := min(ix+1, src.Dx()-1), min(iy+1, src.Dy()-1)
				var total [4]float64
				for _, q := range []struct {
					x, y int
					k    float64
				}{{ix, iy, (1 - dx) * (1 - dy)}, {jx, iy, dx * (1 - dy)}, {ix, jy, (1 - dx) * dy}, {jx, jy, dx * dy}} {
					r, g, b, a := buddyPortrait.At(src.Min.X+q.x, src.Min.Y+q.y).RGBA()
					for i, c := range []uint32{r, g, b, a} {
						total[i] += q.k * float64(c) / 257
					}
				}
				resized.SetRGBA(x, y, color.RGBA{uint8(total[0]), uint8(total[1]), uint8(total[2]), uint8(total[3])})
			}
		}
		origin := image.Pt(int(4*scale), int((h-108)*scale/2))
		draw.Draw(im, resized.Bounds().Add(origin), resized, image.Point{}, draw.Over)
	}
	return im
}

// A small, independent circular close control on the glass surface.
func buddyCloseHit(width int, scale float64, x, y int) bool {
	if scale <= 0 {
		return false
	}
	cx := float64(width)/scale - 29
	return math.Hypot(float64(x)/scale-cx, float64(y)/scale-29) <= 15
}
func paintBuddyClose(im *image.RGBA, scale float64, dark bool) {
	cx := float64(im.Bounds().Dx())/scale - 29
	cy := 29.0
	for y := max(0, int((cy-15)*scale)); y < min(im.Bounds().Dy(), int((cy+15)*scale)); y++ {
		for x := max(0, int((cx-15)*scale)); x < min(im.Bounds().Dx(), int((cx+15)*scale)); x++ {
			dx, dy := (float64(x)+.5)/scale-cx, (float64(y)+.5)/scale-cy
			cov := buddyClamp(.5 + (12-math.Hypot(dx, dy))*scale)
			if cov <= 0 {
				continue
			}
			fill := color.NRGBA{65, 99, 142, uint8(33 * cov)}
			if dark {
				fill = color.NRGBA{200, 220, 251, uint8(34 * cov)}
			}
			r := image.Rect(x, y, x+1, y+1)
			draw.Draw(im, r, &image.Uniform{fill}, image.Point{}, draw.Over)
			if math.Abs(dx) <= 5.3 && math.Abs(dy) <= 5.3 {
				dist := math.Min(math.Abs(dx-dy), math.Abs(dx+dy)) / math.Sqrt2
				a := uint8(230 * buddyClamp(.5+(0.85-dist)*scale))
				ink := color.NRGBA{46, 76, 114, a}
				if dark {
					ink = color.NRGBA{202, 224, 255, a}
				}
				draw.Draw(im, r, &image.Uniform{ink}, image.Point{}, draw.Over)
			}
		}
	}
}
