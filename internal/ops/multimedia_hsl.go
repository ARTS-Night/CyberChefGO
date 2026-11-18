package ops

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
)

func multimediaHSL(ctx context.Context, img *image.NRGBA, args []any) error {
	hue, sat, light := multimediaFloat(args, 0, 0), multimediaFloat(args, 1, 0), multimediaFloat(args, 2, 0)
	if math.IsNaN(hue) || math.IsNaN(sat) || math.IsNaN(light) || math.Abs(hue) > 360 || math.Abs(sat) > 100 || math.Abs(light) > 100 {
		return fmt.Errorf("invalid HSL adjustment")
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.NRGBAAt(x, y)
			r, g, b := float64(p.R)/255, float64(p.G)/255, float64(p.B)/255
			max := math.Max(r, math.Max(g, b))
			min := math.Min(r, math.Min(g, b))
			l := (max + min) / 2
			s, h := 0.0, 0.0
			d := max - min
			if d > 0 {
				s = d / (1 - math.Abs(2*l-1))
				switch max {
				case r:
					h = math.Mod((g-b)/d, 6)
				case g:
					h = (b-r)/d + 2
				default:
					h = (r-g)/d + 4
				}
				h *= 60
			}
			h = math.Mod(h+hue+720, 360)
			s = math.Max(0, math.Min(1, s+sat/100))
			l = math.Max(0, math.Min(1, l+light/100))
			c := (1 - math.Abs(2*l-1)) * s
			t := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
			m := l - c/2
			switch {
			case h < 60:
				r, g, b = c, t, 0
			case h < 120:
				r, g, b = t, c, 0
			case h < 180:
				r, g, b = 0, c, t
			case h < 240:
				r, g, b = 0, t, c
			case h < 300:
				r, g, b = t, 0, c
			default:
				r, g, b = c, 0, t
			}
			img.SetNRGBA(x, y, color.NRGBA{multimediaClamp((r + m) * 255), multimediaClamp((g + m) * 255), multimediaClamp((b + m) * 255), p.A})
		}
	}
	return nil
}
