package gui

import (
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/widget/material"
	"github.com/marrow16/gogol/gui/controls"
	"github.com/marrow16/gogol/gui/icons"
	"github.com/marrow16/gogol/gui/settings"
	"image/color"
	"strings"
)

func newTheme(s *settings.Settings) (*material.Theme, *font.Font) {
	result := material.NewTheme()
	fonts := gofont.Collection()
	result.Shaper = text.NewShaper(text.WithCollection(fonts))
	// find mono font...
	var monoFont *font.Font
	for _, f := range fonts {
		if f.Font.Typeface == "Go Mono" && f.Font.Weight == font.Normal && f.Font.Style == font.Regular {
			monoFont = &f.Font
			break
		}
	}
	controls.Style.MonoFont = monoFont
	switchTheme(s.Theme, result)
	return result, monoFont
}

func switchTheme(name string, theme *material.Theme) {
	switch strings.ToLower(name) {
	case "dark":
		icons.SetDark(true)
		theme.Bg = color.NRGBA{A: 255}
		theme.Fg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		foregroundColor = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		backgroundColor = color.NRGBA{R: 22, G: 22, B: 22, A: 255}
		borderDarkColor = color.NRGBA{R: 80, G: 80, B: 80, A: 255}
		borderLightColor = color.NRGBA{R: 148, G: 148, B: 148, A: 255}
	default:
		icons.SetDark(false)
		theme.Bg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		theme.Fg = color.NRGBA{A: 255}
		foregroundColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
		backgroundColor = color.NRGBA{R: 240, G: 240, B: 239, A: 255}
		borderDarkColor = color.NRGBA{R: 181, G: 181, B: 181, A: 255}
		borderLightColor = color.NRGBA{R: 250, G: 250, B: 250, A: 255}
	}
	// sync controls styling...
	controls.Style.BorderColor = borderColor
	controls.Style.BorderFocusedColor = borderFocusedColor
	controls.Style.BackgroundColor = backgroundColor
	controls.Style.ForegroundColor = foregroundColor
	controls.Style.SelectedColor = selectedColor
	controls.Style.SelectedFocusedColor = selectedFocusedColor
}

var (
	foregroundColor      = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	backgroundColor      = color.NRGBA{R: 240, G: 240, B: 239, A: 255}
	borderColor          = color.NRGBA{R: 181, G: 181, B: 181, A: 255}
	borderDarkColor      = color.NRGBA{R: 181, G: 181, B: 181, A: 255}
	borderLightColor     = color.NRGBA{R: 250, G: 250, B: 250, A: 255}
	borderFocusedColor   = color.NRGBA{R: 102, G: 128, B: 230, A: 230}
	selectedColor        = color.NRGBA{R: 102, G: 128, B: 230, A: 80}
	hoverColor           = color.NRGBA{R: 181, G: 181, B: 181, A: 80}
	selectedFocusedColor = color.NRGBA{R: 102, G: 128, B: 230, A: 160}
	linkColor            = color.NRGBA{R: 102, G: 128, B: 230, A: 255}
	errorColor           = color.NRGBA{R: 200, G: 0, B: 0, A: 255}
)
