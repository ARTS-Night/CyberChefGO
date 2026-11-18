package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var finalBFormats = []string{"Degrees Minutes Seconds", "Degrees Decimal Minutes", "Decimal Degrees", "Geohash", "Military Grid Reference System", "Ordnance Survey National Grid", "Universal Transverse Mercator"}
var finalBDelims = []string{"Auto", "Direction Preceding", "Direction Following", `\n`, "Comma", "Semi-colon", "Colon"}

func finalBOption(name string, values []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
}
func registerFinalB(reg *engine.Registry) {
	registerFinalBScript(reg)
	inputs := append([]string{"Auto"}, finalBFormats...)
	register(reg, engine.Operation{ID: "Convert_co-ordinate_format", Name: "Convert co-ordinate format", Category: "Data format", Description: "Converts one coordinate pair in decimal degrees, degrees and minutes, degrees minutes seconds, or geohash. Grid and Cartesian formats are not supported. Input delimiter selection is not enforced.", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: []engine.Ingredient{finalBOption("Input Format", inputs), finalBOption("Input Delimiter", finalBDelims), finalBOption("Output Format", finalBFormats), finalBOption("Output Delimiter", []string{"Space", `\n`, "Comma", "Semi-colon", "Colon"}), finalBOption("Include Compass Directions", []string{"None", "Before", "After"}), {Name: "Precision", Type: "number", Value: 3}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
			if strings.TrimSpace(string(b)) == "" {
				return b, nil
			}
			lat, lon, e := finalBParse(string(b), engine.ArgString(args, 0, "Auto"))
			if e != nil {
				return nil, e
			}
			p := engine.ArgInt(args, 5, 3)
			if p < 0 || p > 12 {
				return nil, fmt.Errorf("precision must be between 0 and 12")
			}
			s, e := finalBFormat(lat, lon, engine.ArgString(args, 2, "Degrees Minutes Seconds"), engine.ArgString(args, 3, "Space"), engine.ArgString(args, 4, "None"), p)
			return []byte(s), e
		})
	}})
	register(reg, engine.Operation{ID: "Show_on_map", Name: "Show on map", Category: "Data format", Description: "Produces an OpenStreetMap link without network access; accepts decimal degrees, degrees and minutes, degrees minutes seconds, and geohash.", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: []engine.Ingredient{{Name: "Zoom Level", Type: "number", Value: 13}, finalBOption("Input Format", inputs), finalBOption("Input Delimiter", finalBDelims)}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
			if strings.TrimSpace(string(b)) == "" {
				return b, nil
			}
			lat, lon, e := finalBParse(string(b), engine.ArgString(args, 1, "Auto"))
			if e != nil {
				return nil, e
			}
			z := engine.ArgInt(args, 0, 13)
			if z < 0 || z > 19 {
				return nil, fmt.Errorf("zoom must be between 0 and 19")
			}
			return []byte(fmt.Sprintf("Latitude: %.5f, Longitude: %.5f, Zoom: %d\nhttps://www.openstreetmap.org/?mlat=%.5f&mlon=%.5f#map=%d/%.5f/%.5f", lat, lon, z, lat, lon, z, lat, lon)), nil
		})
	}})
}

var finalBNumber = regexp.MustCompile(`[-+]?(?:\d+(?:\.\d*)?|\.\d+)`)

const finalBAlphabet = "0123456789bcdefghjkmnpqrstuvwxyz"

func finalBParse(s, format string) (float64, float64, error) {
	s = strings.TrimSpace(s)
	trimmed := strings.Trim(strings.ToLower(s), ",; \n\r\t")
	if format == "Geohash" || (format == "Auto" && !strings.ContainsAny(trimmed, ` ,;:°'"`) && strings.IndexFunc(trimmed, func(r rune) bool { return r >= 'a' && r <= 'z' }) >= 0) {
		lat, lon := [2]float64{-90, 90}, [2]float64{-180, 180}
		even := true
		if len(trimmed) == 0 || len(trimmed) > 12 {
			return 0, 0, fmt.Errorf("invalid geohash")
		}
		for _, c := range trimmed {
			v := strings.IndexRune(finalBAlphabet, c)
			if v < 0 {
				return 0, 0, fmt.Errorf("invalid geohash")
			}
			for bit := 4; bit >= 0; bit-- {
				a := &lat
				if even {
					a = &lon
				}
				m := (a[0] + a[1]) / 2
				if v&(1<<bit) != 0 {
					a[0] = m
				} else {
					a[1] = m
				}
				even = !even
			}
		}
		return (lat[0] + lat[1]) / 2, (lon[0] + lon[1]) / 2, nil
	}
	if format != "Auto" && format != "Decimal Degrees" && format != "Degrees Decimal Minutes" && format != "Degrees Minutes Seconds" {
		return 0, 0, fmt.Errorf("unsupported coordinate format: %s", format)
	}
	nums := finalBNumber.FindAllString(s, -1)
	n := 1
	if format == "Degrees Decimal Minutes" {
		n = 2
	} else if format == "Degrees Minutes Seconds" {
		n = 3
	} else if format == "Auto" {
		if len(nums) == 4 {
			n = 2
		} else if len(nums) == 6 {
			n = 3
		}
	}
	if len(nums) != 2*n {
		return 0, 0, fmt.Errorf("expected one latitude and longitude")
	}
	vals := [2]float64{}
	for i := 0; i < 2; i++ {
		d, e := strconv.ParseFloat(nums[i*n], 64)
		if e != nil {
			return 0, 0, e
		}
		sign := 1.0
		if strings.HasPrefix(nums[i*n], "-") {
			sign = -1
		}
		v := math.Abs(d)
		for j := 1; j < n; j++ {
			x, e := strconv.ParseFloat(nums[i*n+j], 64)
			if e != nil || x < 0 || x >= 60 {
				return 0, 0, fmt.Errorf("invalid minutes or seconds")
			}
			v += x / math.Pow(60, float64(j))
		}
		vals[i] = sign * v
	}
	upper := strings.ToUpper(s)
	if strings.Contains(upper, "S") {
		vals[0] = -math.Abs(vals[0])
	}
	if strings.Contains(upper, "W") {
		vals[1] = -math.Abs(vals[1])
	}
	if math.Abs(vals[0]) > 90 || math.Abs(vals[1]) > 180 {
		return 0, 0, fmt.Errorf("coordinate out of range")
	}
	return vals[0], vals[1], nil
}
func finalBFormat(lat, lon float64, format, delim, dir string, p int) (string, error) {
	sep, ok := map[string]string{"Space": " ", `\n`: "\n", "Comma": ",", "Semi-colon": ";", "Colon": ":"}[delim]
	if !ok {
		return "", fmt.Errorf("invalid delimiter")
	}
	if format == "Geohash" {
		if p < 1 {
			return "", fmt.Errorf("geohash precision must be positive")
		}
		a, b := [2]float64{-90, 90}, [2]float64{-180, 180}
		var out strings.Builder
		even := true
		v, bits := 0, 0
		for out.Len() < p {
			r := &a
			x := lat
			if even {
				r = &b
				x = lon
			}
			m := (r[0] + r[1]) / 2
			v <<= 1
			if x >= m {
				v++
				r[0] = m
			} else {
				r[1] = m
			}
			even = !even
			bits++
			if bits == 5 {
				out.WriteByte(finalBAlphabet[v])
				v, bits = 0, 0
			}
		}
		return out.String() + sep, nil
	}
	if format != "Decimal Degrees" && format != "Degrees Decimal Minutes" && format != "Degrees Minutes Seconds" {
		return "", fmt.Errorf("unsupported coordinate format: %s", format)
	}
	render := func(x float64, positive, negative string) string {
		sign := ""
		d := positive
		if math.Signbit(x) {
			sign = "-"
			d = negative
		}
		x = math.Abs(x)
		num := func(f float64) string { return strconv.FormatFloat(f, 'f', p, 64) }
		var s string
		switch format {
		case "Decimal Degrees":
			s = num(x) + "°"
		case "Degrees Decimal Minutes":
			deg := math.Floor(x)
			s = fmt.Sprintf("%.0f° %s'", deg, num((x-deg)*60))
		case "Degrees Minutes Seconds":
			deg := math.Floor(x)
			m := (x - deg) * 60
			min := math.Floor(m)
			s = fmt.Sprintf("%.0f° %.0f' %s\"", deg, min, num((m-min)*60))
		}
		if dir == "None" {
			return sign + s
		}
		if dir == "Before" {
			return d + s
		}
		return s + d
	}
	return render(lat, "N", "S") + sep + render(lon, "E", "W") + sep, nil
}
