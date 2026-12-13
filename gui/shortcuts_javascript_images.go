package gui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/dop251/goja"
	"github.com/marrow16/gogol/gui/controls"
	"github.com/marrow16/gogol/gui/shortcuts"
	"github.com/marrow16/gogol/imaging"
	"github.com/marrow16/gogol/patterns"
	"golang.org/x/image/colornames"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/gofont/gosmallcapsitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

func registerJavascriptImages(core *Core, rt *goja.Runtime, ah shortcuts.ActionHolder, basePath string) {
	jsi := &jsImages{
		core:     core,
		rt:       rt,
		ah:       ah,
		basePath: jsPath(basePath),
	}
	_ = rt.Set("images", jsi)
	_ = rt.Set("Image", func(call goja.ConstructorCall) *goja.Object {
		if len(call.Arguments) > 1 {
			wd := max(call.Arguments[0].ToInteger(), 0)
			ht := max(call.Arguments[1].ToInteger(), 0)
			var palette color.Palette
			if len(call.Arguments) > 2 {
				// palette colors...
				for _, arg := range call.Arguments[2:] {
					v := arg.Export()
					switch vt := v.(type) {
					case string:
						if c, ok := parseColorAlpha(vt); ok {
							palette = append(palette, c)
						}
					}
				}
			}
			if len(palette) > 0 {
				return rt.ToValue(&jsImage{
					jsi:      jsi,
					paletted: true,
					palette:  palette,
					imgP:     image.NewPaletted(image.Rectangle{Max: image.Point{X: int(wd), Y: int(ht)}}, palette),
				}).ToObject(rt)
			}
			return rt.ToValue(&jsImage{
				jsi: jsi,
				img: image.NewNRGBA(image.Rectangle{Max: image.Point{X: int(wd), Y: int(ht)}}),
			}).ToObject(rt)
		}
		return nil
	})
	_ = rt.Set("Color", func(call goja.ConstructorCall) *goja.Object {
		c := color.NRGBA{A: 0xff}
		if len(call.Arguments) > 0 {
			first := call.Argument(0).Export()
			switch ft := first.(type) {
			case string:
				if sc, ok := parseColorAlpha(ft); ok {
					c = sc
				} else if nc, ok := colornames.Map[strings.ReplaceAll(strings.ToLower(ft), " ", "")]; ok {
					c.R, c.G, c.B = nc.R, nc.G, nc.B
				}
			case map[string]any:
				mv := jsItemDecoder(ft)
				for k := range mv {
					switch strings.ToLower(k) {
					case "r", "red":
						c.R = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "g", "green":
						c.G = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "b", "blue":
						c.B = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "a", "alpha":
						c.A = uint8(min(max(mv.integer(k, 0), 0), 255))
					}
				}
			default:
				c.R = uint8(min(max(call.Arguments[0].ToInteger(), 0), 255))
				c.G, c.B = c.R, c.R
				if len(call.Arguments) > 1 {
					c.G = uint8(min(max(call.Arguments[1].ToInteger(), 0), 255))
					if len(call.Arguments) > 2 {
						c.B = uint8(min(max(call.Arguments[2].ToInteger(), 0), 255))
						if len(call.Arguments) > 3 {
							c.A = uint8(min(max(call.Arguments[3].ToInteger(), 0), 255))
						}
					}
				}
			}
		}
		return rt.ToValue(&jsColor{c: c}).ToObject(rt)
	})
}

type jsImages struct {
	core     *Core
	rt       *goja.Runtime
	ah       shortcuts.ActionHolder
	basePath jsPath
}

func (j *jsImages) logError(err error, fname string) {
	if j.core.shortcutErrorLogger != nil {
		j.core.shortcutErrorLogger.Error(err, &j.ah, jsCallInfo(j.rt, fname)...)
	}
	if j.rt.Get("exceptions").ToBoolean() {
		panic(j.rt.ToValue(err.Error()))
	}
}

func (j *jsImages) FromImage(img image.Image) *jsImage {
	if pImg, ok := img.(*image.Paletted); ok {
		return &jsImage{
			jsi:      j,
			paletted: true,
			palette:  pImg.Palette,
			imgP:     pImg,
		}
	} else if imgN, ok := img.(*image.NRGBA); ok {
		return &jsImage{
			jsi: j,
			img: imgN,
		}
	}
	return nil
}

func (j *jsImages) Load(filename string, args ...any) *jsImage {
	var err error
	var result *jsImage
	loadMetadata := false
	if len(args) > 0 {
		if b, ok := args[0].(bool); ok {
			loadMetadata = b
		}
	}
	if filename, err = j.basePath.resolve(filename, false); err == nil {
		var f *os.File
		if f, err = os.Open(filename); err == nil {
			defer func() {
				_ = f.Close()
			}()
			var img image.Image
			_ = loadMetadata
			if img, err = png.Decode(f); err == nil {
				if pImg, ok := img.(*image.Paletted); ok {
					result = &jsImage{
						jsi:      j,
						paletted: true,
						palette:  pImg.Palette,
						imgP:     pImg,
					}
				} else if imgN, ok := img.(*image.NRGBA); ok {
					result = &jsImage{
						jsi: j,
						img: imgN,
					}
				} else {
					err = errors.New("invalid image type")
				}
				if err == nil && loadMetadata {
					if _, sErr := f.Seek(0, io.SeekStart); sErr == nil {
						result.metadata, _ = imaging.PngMetadata(f)
					}
				}
			}
		}
	}
	if err != nil {
		j.logError(err, "images.Load()")
		return nil
	}
	return result
}

func (j *jsImages) LoadBase64(encoded string) *jsImage {
	if idx := strings.Index(encoded, ","); strings.HasPrefix(encoded, "data:") && idx > 0 {
		encoded = encoded[idx+1:]
	}
	var result *jsImage
	var err error
	var data []byte
	if data, err = base64.StdEncoding.DecodeString(encoded); err == nil {
		var img image.Image
		if img, err = png.Decode(bytes.NewReader(data)); err == nil {
			if pImg, ok := img.(*image.Paletted); ok {
				result = &jsImage{
					jsi:      j,
					paletted: true,
					palette:  pImg.Palette,
					imgP:     pImg,
				}
			} else if imgN, ok := img.(*image.NRGBA); ok {
				result = &jsImage{
					jsi: j,
					img: imgN,
				}
			} else {
				err = errors.New("invalid image type")
			}
		}
	}
	if err != nil {
		j.logError(err, "images.LoadBase64()")
		return nil
	}
	return result
}

func (j *jsImages) MeasureText(txt string, args ...any) int {
	if len(txt) == 0 {
		return 0
	}
	typeface, size, dpi := fontArgs(args, 0)
	if f, err := fontCache.get(typeface, size, dpi); err == nil {
		defer func() {
			_ = f.Close()
		}()
		d := font.Drawer{
			Face: f,
		}
		adv := d.MeasureString(txt)
		return adv.Ceil()
	}
	return -1
}

func (j *jsImages) LoadTTF(typefaceName string, filename string) bool {
	fontCache.mutex.Lock()
	defer fontCache.mutex.Unlock()
	if _, ok := fontCache.fonts[typefaceName]; !ok || typefaceName == "" {
		var err error
		if filename, err = j.basePath.resolve(filename, false); err == nil {
			var f *os.File
			if f, err = os.Open(filename); err == nil {
				defer func() {
					_ = f.Close()
				}()
				var data []byte
				if data, err = io.ReadAll(f); err == nil {
					var pf *opentype.Font
					if pf, err = opentype.Parse(data); err == nil {
						fontCache.fonts[typefaceName] = pf
						if parts := strings.Split(strings.ToLower(typefaceName), "."); len(parts) > 1 {
							slices.Sort(parts)
							fontCache.fonts[strings.Join(parts, " ")] = pf
						}
						return true
					}
				}
			}
		}
		j.logError(err, "images.LoadTTF")
		return false
	}
	return true
}

type jsImage struct {
	jsi      *jsImages
	img      *image.NRGBA
	paletted bool
	palette  color.Palette
	imgP     *image.Paletted
	metadata [][2]string
}

func (i *jsImage) image() image.Image {
	if i.paletted {
		return i.imgP
	}
	return i.img
}

func (i *jsImage) Save(filename string, args ...any) bool {
	var metadata [][2]string
	if len(args) > 0 {
		if metadataArg, ok := args[0].(map[string]any); ok {
			for k, v := range metadataArg {
				metadata = append(metadata, [2]string{
					k, fmt.Sprintf("%v", v),
				})
			}
			slices.SortFunc(metadata, func(a, b [2]string) int {
				return strings.Compare(a[0], b[0])
			})
		}
	}
	var err error
	if filename, err = i.jsi.basePath.resolve(filename, true); err == nil {
		var f *os.File
		if f, err = os.Create(filename); err == nil {
			defer func() {
				_ = f.Close()
			}()
			if len(metadata) > 0 {
				err = imaging.PngEncode(f, i.image(), metadata)
			} else {
				err = png.Encode(f, i.image())
			}
		}
	}
	if err != nil {
		i.jsi.logError(err, "image.Save")
		return false
	}
	return true
}

func (i *jsImage) Width() int {
	return i.image().Bounds().Dx()
}

func (i *jsImage) Height() int {
	return i.image().Bounds().Dy()
}

func (i *jsImage) Size() map[string]any {
	bounds := i.image().Bounds()
	return map[string]any{
		"width":  bounds.Dx(),
		"height": bounds.Dy(),
	}
}

func (i *jsImage) setPixel(x, y int, c color.Color, over bool) {
	if i.paletted {
		i.imgP.Set(x, y, c)
	} else if !over {
		i.img.Set(x, y, c)
	} else {
		src := color.NRGBAModel.Convert(c).(color.NRGBA)
		if src.A < 255 {
			dst := i.img.NRGBAAt(x, y)
			src = color.NRGBAModel.Convert(color.RGBA{
				R: uint8((uint16(src.R)*uint16(src.A) + uint16(dst.R)*uint16(dst.A)*(255-uint16(src.A))/255) / 255),
				G: uint8((uint16(src.G)*uint16(src.A) + uint16(dst.G)*uint16(dst.A)*(255-uint16(src.A))/255) / 255),
				B: uint8((uint16(src.B)*uint16(src.A) + uint16(dst.B)*uint16(dst.A)*(255-uint16(src.A))/255) / 255),
				A: uint8(uint16(src.A) + uint16(dst.A)*(255-uint16(src.A))/255),
			}).(color.NRGBA)
		}
		i.img.SetNRGBA(x, y, src)
	}
}

type jsColor struct {
	c color.NRGBA
}

func colorToJsColor(c color.Color) *jsColor {
	return &jsColor{c: color.NRGBAModel.Convert(c).(color.NRGBA)}
}

func (c *jsColor) RGBA() (r, g, b, a uint32) {
	return c.c.RGBA()
}

func (c *jsColor) String() string {
	if c.c.A != 0xff {
		return fmt.Sprintf("#%02X%02X%02X%02X", c.c.R, c.c.G, c.c.B, c.c.A)
	} else {
		return fmt.Sprintf("#%02X%02X%02X", c.c.R, c.c.G, c.c.B)
	}
}

func (c *jsColor) R(arg ...any) int {
	if len(arg) > 0 {
		switch at := arg[0].(type) {
		case int:
			c.c.R = uint8(max(min(at, 255), 0))
		case int64:
			c.c.R = uint8(max(min(at, 255), 0))
		}
	}
	return int(c.c.R)
}

func (c *jsColor) G(arg ...any) int {
	if len(arg) > 0 {
		switch at := arg[0].(type) {
		case int:
			c.c.G = uint8(max(min(at, 255), 0))
		case int64:
			c.c.G = uint8(max(min(at, 255), 0))
		}
	}
	return int(c.c.G)
}

func (c *jsColor) B(arg ...any) int {
	if len(arg) > 0 {
		switch at := arg[0].(type) {
		case int:
			c.c.B = uint8(max(min(at, 255), 0))
		case int64:
			c.c.B = uint8(max(min(at, 255), 0))
		}
	}
	return int(c.c.B)
}

func (c *jsColor) A(arg ...any) int {
	if len(arg) > 0 {
		switch at := arg[0].(type) {
		case int:
			c.c.A = uint8(max(min(at, 255), 0))
		case int64:
			c.c.A = uint8(max(min(at, 255), 0))
		}
	}
	return int(c.c.A)
}

func (c *jsColor) Hue() float64 {
	h, _, _ := controls.ToHsv(c.c)
	return float64(h)
}

func (c *jsColor) Saturation() float64 {
	_, s, _ := controls.ToHsv(c.c)
	return float64(s)
}

func (c *jsColor) Value() float64 {
	_, _, v := controls.ToHsv(c.c)
	return float64(v)
}

func (c *jsColor) PerceptualLightness() float64 {
	return float64(controls.PerceptualLightness(c.c))
}

func (i *jsImage) colorArg(v any) (color.Color, bool) {
	switch arg := v.(type) {
	case nil:
		return color.NRGBA{A: 255}, true
	case *jsColor:
		return arg.c, true
	case color.Color:
		return arg, true
	case string:
		if c, ok := parseColorAlpha(arg); ok {
			return c, true
		}
	case int64:
		if i.paletted && arg >= 0 && int(arg) < len(i.palette) {
			return i.palette[arg], true
		}
	case int:
		if i.paletted && arg >= 0 && arg < len(i.palette) {
			return i.palette[arg], true
		}
	}
	return nil, false
}

func overArg(args []any, idx int) bool {
	if idx < len(args) {
		if b, ok := args[idx].(bool); ok {
			return b
		}
	}
	return false
}

func fontArgs(args []any, idx int) (typeface string, size float64, dpi float64) {
	size = 10
	dpi = 72
	if idx < len(args) {
		if m, ok := args[idx].(map[string]any); ok {
			opts := jsItemDecoder(m)
			size = float64(max(opts.float("size", float32(size)), 1))
			dpi = float64(max(opts.float("dpi", float32(dpi)), 1))
			if s, ok := opts.isString("face"); ok {
				typeface = s
			}
			if s, ok := opts.isString("typeface"); ok {
				typeface = s
			}
		}
	}
	return typeface, size, dpi
}

func (i *jsImage) Pixel(x, y int, args ...any) *jsColor {
	result := i.image().At(x, y)
	if len(args) > 0 {
		if c, ok := i.colorArg(args[0]); ok {
			i.setPixel(x, y, c, overArg(args, 1))
		}
	}
	return colorToJsColor(result)
}

func (i *jsImage) FillRect(x, y int, width, height int, c any, args ...any) *jsImage {
	if clr, ok := i.colorArg(c); ok {
		over := overArg(args, 0)
		for yp := range height {
			yy := yp + y
			for xp := range width {
				i.setPixel(xp+x, yy, clr, over)
			}
		}
	}
	return i
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (i *jsImage) Line(x, y int, x2, y2 int, c any, args ...any) *jsImage {
	if clr, ok := i.colorArg(c); ok {
		over := overArg(args, 0)
		dx := abs(x2 - x)
		dy := -abs(y2 - y)
		sx := 1
		sy := 1
		if x > x2 {
			sx = -1
		}
		if y > y2 {
			sy = -1
		}
		e := dx + dy
		for {
			i.setPixel(x, y, clr, over)
			if x == x2 && y == y2 {
				break
			}
			e2 := 2 * e
			if e2 >= dy {
				e += dy
				x += sx
			}
			if e2 <= dx {
				e += dx
				y += sy
			}
		}
	}
	return i
}

func (i *jsImage) Ellipse(x, y, x2, y2 int, c any, args ...any) *jsImage {
	if clr, ok := i.colorArg(c); ok {
		over := overArg(args, 0)
		rx := (x2 - x) / 2
		ry := (y2 - y) / 2
		cx := x + rx
		cy := y + ry
		rx2 := rx * rx
		ry2 := ry * ry
		px := 0
		py := ry
		dx := 0
		dy := 2 * rx2 * py
		p1 := ry2 - rx2*ry + rx2/4
		for dx < dy {
			i.setPixel(cx+px, cy+py, clr, over)
			i.setPixel(cx-px, cy+py, clr, over)
			i.setPixel(cx+px, cy-py, clr, over)
			i.setPixel(cx-px, cy-py, clr, over)
			px++
			dx += 2 * ry2
			if p1 < 0 {
				p1 += dx + ry2
			} else {
				py--
				dy -= 2 * rx2
				p1 += dx - dy + ry2
			}
		}
		p2 := ry2*(px*px+px) + rx2*(py-1)*(py-1) - rx2*ry2
		for py >= 0 {
			i.setPixel(cx+px, cy+py, clr, over)
			i.setPixel(cx-px, cy+py, clr, over)
			i.setPixel(cx+px, cy-py, clr, over)
			i.setPixel(cx-px, cy-py, clr, over)
			py--
			dy -= 2 * rx2
			if p2 > 0 {
				p2 += rx2 - dy
			} else {
				px++
				dx += 2 * ry2
				p2 += dx - dy + rx2
			}
		}
	}
	return i
}

func (i *jsImage) Copy(x, y, width, height int) *jsImage {
	bounds := i.image().Bounds()
	if width < 0 {
		width = bounds.Max.X - x
	}
	if height < 0 {
		height = bounds.Max.Y - y
	}
	if width <= 0 || height <= 0 {
		return nil
	}
	dst := &jsImage{
		jsi: i.jsi,
	}
	if i.paletted {
		dst.paletted = true
		dst.palette = i.palette
		dst.imgP = image.NewPaletted(
			image.Rect(0, 0, width, height),
			i.palette,
		)
	} else {
		dst.img = image.NewNRGBA(image.Rect(0, 0, width, height))
	}
	srcRect := image.Rect(x, y, x+width, y+height)
	clipped := srcRect.Intersect(bounds)
	if clipped.Empty() {
		return dst
	}
	dstRect := clipped.Sub(srcRect.Min)
	if i.paletted {
		draw.Draw(dst.imgP, dstRect, i.imgP, clipped.Min, draw.Src)
	} else {
		draw.Draw(dst.img, dstRect, i.img, clipped.Min, draw.Src)
	}
	return dst
}

func (i *jsImage) Shift(x, y, x2, y2 int, h, v int, args ...any) *jsImage {
	r := image.Rect(x, y, x2, y2).Intersect(i.image().Bounds())
	if r.Empty() || (h == 0 && v == 0) {
		return i
	}
	// calculate the overlapping source and destination regions...
	src := r.Intersect(r.Sub(image.Pt(h, v)))
	dst := src.Add(image.Pt(h, v))
	if i.paletted {
		img := i.imgP
		if !src.Empty() {
			for row := 0; row < src.Dy(); row++ {
				y := row
				if v > 0 {
					y = src.Dy() - 1 - row
				}
				s := img.PixOffset(src.Min.X, src.Min.Y+y)
				d := img.PixOffset(dst.Min.X, dst.Min.Y+y)
				copy(img.Pix[d:d+src.Dx()], img.Pix[s:s+src.Dx()])
			}
		}
	} else {
		img := i.img
		if !src.Empty() {
			for row := 0; row < src.Dy(); row++ {
				y := row
				if v > 0 {
					y = src.Dy() - 1 - row
				}
				s := img.PixOffset(src.Min.X, src.Min.Y+y)
				d := img.PixOffset(dst.Min.X, dst.Min.Y+y)
				length := src.Dx() * 4
				copy(img.Pix[d:d+length], img.Pix[s:s+length])
			}
		}
	}
	if len(args) > 0 {
		if fillColor, f := i.colorArg(args[0]); f {
			// remaining exposed regions are filled with specified color...
			fill := func(r image.Rectangle) {
				if !r.Empty() {
					if i.paletted {
						draw.Draw(i.imgP, r, &image.Uniform{C: fillColor}, image.Point{}, draw.Src)
					} else {
						draw.Draw(i.img, r, &image.Uniform{C: fillColor}, image.Point{}, draw.Src)
					}
				}
			}
			if src.Empty() {
				fill(r)
			} else {
				// fill the exposed top and bottom
				fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, dst.Min.Y))
				fill(image.Rect(r.Min.X, dst.Max.Y, r.Max.X, r.Max.Y))
				// fill the exposed left and right
				fill(image.Rect(r.Min.X, dst.Min.Y, dst.Min.X, dst.Max.Y))
				fill(image.Rect(dst.Max.X, dst.Min.Y, r.Max.X, dst.Max.Y))
			}
		}
	}
	return i
}

func (i *jsImage) FillEllipse(x, y, x2, y2 int, c any, args ...any) *jsImage {
	if clr, ok := i.colorArg(c); ok {
		over := overArg(args, 0)
		rx := (x2 - x) / 2
		ry := (y2 - y) / 2
		cx := x + rx
		cy := y + ry
		rx2 := rx * rx
		ry2 := ry * ry
		px := 0
		py := ry
		dx := 0
		dy := 2 * rx2 * py
		drawSpan := func(y, x1, x2 int) {
			i.Line(x1, y, x2, y, clr, over)
		}
		p1 := ry2 - rx2*ry + rx2/4
		for dx < dy {
			drawSpan(cy+py, cx-px, cx+px)
			drawSpan(cy-py, cx-px, cx+px)
			px++
			dx += 2 * ry2
			if p1 < 0 {
				p1 += dx + ry2
			} else {
				py--
				dy -= 2 * rx2
				p1 += dx - dy + ry2
			}
		}
		p2 := ry2*(px*px+px) + rx2*(py-1)*(py-1) - rx2*ry2
		for py >= 0 {
			drawSpan(cy+py, cx-px, cx+px)
			drawSpan(cy-py, cx-px, cx+px)
			py--
			dy -= 2 * rx2
			if p2 > 0 {
				p2 += rx2 - dy
			} else {
				px++
				dx += 2 * ry2
				p2 += dx - dy + rx2
			}
		}
	}
	return i
}

/*
func (i *jsImage) DrawImage(x, y int, args ...any) *jsImage {
	if len(args) > 0 {
		if other, ok := args[0].(*jsImage); ok {
			over := overArg(args, 1)
			otherImg := other.image()
			bounds := otherImg.Bounds()
			for xp := range bounds.Dx() {
				for yp := range bounds.Dy() {
					c := otherImg.At(xp, yp)
					i.setPixel(xp+x, yp+y, c, over)
				}
			}
		}
	}
	return i
}
*/

func (i *jsImage) DrawImage(x, y int, args ...any) *jsImage {
	if len(args) > 0 {
		if other, ok := args[0].(*jsImage); ok {
			otherImg := other.image()
			over := false
			useX := false
			var useWidth int
			var useHeight int
			var useScaling string
			if len(args) > 1 {
				a := args[1]
				switch arg := a.(type) {
				case bool:
					over = arg
				case map[string]any:
					useX = true
					ob := otherImg.Bounds()
					opts := jsItemDecoder(arg)
					useWidth = max(opts.integer("width", ob.Dx()), 0)
					useHeight = max(opts.integer("height", ob.Dy()), 0)
					if s, ok := opts.isString("scaling"); ok {
						useScaling = s
					}
				}
			}
			if useX {
				dst := image.NewRGBA(image.Rect(0, 0, useWidth, useHeight))
				switch strings.ToLower(useScaling) {
				case "nearestneighbor", "nearest-neighbor":
					xdraw.NearestNeighbor.Scale(dst, dst.Bounds(), otherImg, otherImg.Bounds(), xdraw.Over, nil)
				case "approx", "approxbilinear", "approx-bilinear", "approx-bi-linear":
					xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), otherImg, otherImg.Bounds(), xdraw.Over, nil)
				case "bilinear", "bi-linear":
					xdraw.BiLinear.Scale(dst, dst.Bounds(), otherImg, otherImg.Bounds(), xdraw.Over, nil)
				default:
					xdraw.CatmullRom.Scale(dst, dst.Bounds(), otherImg, otherImg.Bounds(), xdraw.Over, nil)
				}
				otherImg = dst
			}
			bounds := otherImg.Bounds()
			for xp := range bounds.Dx() {
				for yp := range bounds.Dy() {
					c := otherImg.At(xp, yp)
					i.setPixel(xp+x, yp+y, c, over)
				}
			}
		}
	}
	return i
}

func (i *jsImage) DrawPattern(x, y int, args ...any) *jsImage {
	if len(args) > 0 {
		var patt patterns.Pattern
		switch at := args[0].(type) {
		case patterns.Pattern:
			patt = at
		case *patterns.Pattern:
			patt = *at
		default:
			return i
		}
		over := overArg(args, 2)
		cs := i.jsi.core.settings.CellSize
		border := i.jsi.core.settings.CellBorders
		borderSize := 1
		ac := i.jsi.core.settings.CellAliveColor
		dc := i.jsi.core.settings.CellDeadColor
		interlaced := false
		if len(args) > 1 {
			if mv, ok := args[1].(map[string]any); ok {
				ops := jsItemDecoder(mv)
				cs = max(ops.integer("cellSize", cs), 1)
				border = ops.bool("borders", border)
				borderSize = max(ops.integer("borderSize", borderSize), 1)
				if c := ops.color("aliveColor"); c != nil {
					ac = *c
				}
				if c := ops.color("deadColor"); c != nil {
					dc = *c
				}
				interlaced = ops.bool("interlaced", interlaced)
			}
		}
		bOff := 0
		if border {
			bOff = borderSize
		}
		patt.DrawTo(patterns.Rotate0, func(row, col int, alive bool) {
			xMin := x + (col * (cs + bOff))
			yMin := y + (row * (cs + bOff))
			if alive {
				i.FillRect(xMin, yMin, cs, cs, ac, over)
			} else if !interlaced {
				i.FillRect(xMin, yMin, cs, cs, dc, over)
			}
		})
	}
	return i
}

func (i *jsImage) Text(x, y int, txt string, c any, args ...any) *jsImage {
	if clr, ok := i.colorArg(c); ok && len(txt) > 0 {
		typeface, size, dpi := fontArgs(args, 0)
		if f, err := fontCache.get(typeface, size, dpi); err == nil {
			defer func() {
				_ = f.Close()
			}()
			var dst draw.Image
			if i.paletted {
				dst = i.imgP
			} else {
				dst = i.img
			}
			d := font.Drawer{
				Dst:  dst,
				Src:  image.NewUniform(clr),
				Face: f,
				Dot:  fixed.P(x, y),
			}
			d.DrawString(txt)
		}
	}
	return i
}

func (i *jsImage) Metadata() any {
	result := map[string]any{}
	for _, m := range i.metadata {
		result[m[0]] = m[1]
	}
	return result
}

func (i *jsImage) Palette() any {
	if i.paletted {
		result := make([]any, 0, len(i.palette))
		for _, c := range i.palette {
			result = append(result, colorToJsColor(c))
		}
		return result
	}
	return nil
}

var fontCache = &fontCacher{
	fonts: make(map[string]*opentype.Font),
}

type fontCacher struct {
	mutex sync.Mutex
	fonts map[string]*opentype.Font
}

func (f *fontCacher) get(typeface string, size float64, dpi float64) (ff font.Face, err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	typeface = f.normalizeTypeface(typeface)
	parsed, ok := f.fonts[typeface]
	if !ok {
		switch typeface {
		case "", "goregular":
			parsed, err = opentype.Parse(goregular.TTF)
		case "gobold":
			parsed, err = opentype.Parse(gobold.TTF)
		case "goitalic":
			parsed, err = opentype.Parse(goitalic.TTF)
		case "gobolditalic":
			parsed, err = opentype.Parse(gobolditalic.TTF)
		case "gomedium":
			parsed, err = opentype.Parse(gomedium.TTF)
		case "gomediumitalic":
			parsed, err = opentype.Parse(gomediumitalic.TTF)
		case "gomono":
			parsed, err = opentype.Parse(gomono.TTF)
		case "gomonobold":
			parsed, err = opentype.Parse(gomonobold.TTF)
		case "gomonoitalic":
			parsed, err = opentype.Parse(gomonoitalic.TTF)
		case "gomonobolditalic":
			parsed, err = opentype.Parse(gomonobolditalic.TTF)
		case "gosmallcaps":
			parsed, err = opentype.Parse(gosmallcaps.TTF)
		case "gosmallcapsitalic":
			parsed, err = opentype.Parse(gosmallcapsitalic.TTF)
		default:
			return nil, fmt.Errorf("unknown typeface: %q", typeface)
		}
		f.fonts[typeface] = parsed
	}
	return opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    size,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
}

func (f *fontCacher) normalizeTypeface(typeface string) string {
	if _, ok := fontCache.fonts[typeface]; ok {
		return typeface
	}
	if k, ok := knownTypefaces[strings.ToLower(typeface)]; ok {
		return k
	}
	names := strings.Split(strings.ToLower(typeface), " ")
	slices.Sort(names)
	if k, ok := knownTypefaces[strings.Join(names, " ")]; ok {
		return k
	}
	return typeface
}

var knownTypefaces = map[string]string{
	"":                    "",
	"regular":             "goregular",
	"bold":                "gobold",
	"regularbold":         "gobold",
	"bold regular":        "gobold",
	"italic":              "goitalic",
	"regularitalic":       "goitalic",
	"italic regular":      "goitalic",
	"bolditalic":          "gobolditalic",
	"regularbolditalic":   "gobolditalic",
	"bold italic":         "gobolditalic",
	"bold italic regular": "gobolditalic",
	"medium":              "gomedium",
	"mediumitalic":        "gomediumitalic",
	"italic medium":       "gomediumitalic",
	"mono":                "gomono",
	"monobold":            "gomonobold",
	"bold mono":           "gomonobold",
	"monoitalic":          "gomonoitalic",
	"italic mono":         "gomonoitalic",
	"monobolditalic":      "gomonobolditalic",
	"bold italic mono":    "gomonobolditalic",
	"smallcaps":           "gosmallcaps",
	"smallcapsitalic":     "gosmallcapsitalic",
	"italic smallcaps":    "gosmallcapsitalic",
}
