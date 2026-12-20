package gui

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"github.com/marrow16/gogol/gui/controls"
	"image"
	"image/color"
	"strings"
)

type colorsPopout struct {
	parent      *menuPopup
	core        *Core
	alive       *controls.ColorPicker
	dead        *controls.ColorPicker
	border      *controls.ColorPicker
	chkBorders  *controls.Checkbox
	selectTheme *controls.Select[string]
}

func newColorsPopout(p *menuPopup, c *Core) *colorsPopout {
	result := &colorsPopout{
		parent:     p,
		core:       c,
		chkBorders: controls.NewCheckBox(theme, "Show Borders", c.settings.CellBorders),
	}
	favourites := controls.NewFavouriteColors(
		&p.core.settings.CellAliveColor,
		&p.core.settings.CellDeadColor,
		&p.core.settings.CellBorderColor,
	)
	result.alive = controls.NewColorPicker(theme, c.settings.CellAliveColor, func(c color.NRGBA) {
		if !colorEqual(p.core.settings.CellAliveColor, c) {
			p.core.settings.CellAliveColor = c
			p.core.gridHolder.grid.Draw()
		}
	}).Direction(true).WithFavourites(favourites)
	result.dead = controls.NewColorPicker(theme, c.settings.CellDeadColor, func(c color.NRGBA) {
		if !colorEqual(p.core.settings.CellDeadColor, c) {
			p.core.settings.CellDeadColor = c
			p.core.gridHolder.grid.Draw()
		}
	}).Direction(true).WithFavourites(favourites)
	result.border = controls.NewColorPicker(theme, c.settings.CellBorderColor, func(c color.NRGBA) {
		if !colorEqual(p.core.settings.CellBorderColor, c) {
			p.core.settings.CellBorderColor = c
			p.core.gridHolder.rebuild()
		}
	}).Direction(true).WithFavourites(favourites)
	c.settingsChangeListen(result.reset)
	result.selectTheme = controls.NewSelect(theme, -1, []string{"Light", "Dark"}, result.themeChanged, nil).
		Openable(true).Direction(false).Wrap(true)
	if strings.ToLower(c.settings.Theme) == "dark" {
		result.selectTheme.SetSelected(1)
	}
	return result
}

func colorEqual(a, b color.NRGBA) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B
}

func (p *colorsPopout) reset() {
	p.alive.SetValue(p.core.settings.CellAliveColor)
	p.dead.SetValue(p.core.settings.CellDeadColor)
	p.border.SetValue(p.core.settings.CellBorderColor)
	p.chkBorders.SetChecked(p.core.settings.CellBorders)
}

func (p *colorsPopout) themeChanged(idx int) {
	th := strings.ToLower(p.selectTheme.SelectedValue())
	if p.core.settings.Theme != th {
		p.core.settings.Theme = th
		switchTheme(th, theme)
	}
}

func (p *colorsPopout) hasFocus(gtx layout.Context) bool {
	return p.chkBorders.IsFocused(gtx) ||
		p.alive.IsFocused(gtx) || p.dead.IsFocused(gtx) || p.border.IsFocused(gtx) ||
		p.selectTheme.IsFocused(gtx)
}

func (p *colorsPopout) layout(gtx layout.Context) layout.Dimensions {
	if ok := p.chkBorders.Update(gtx); ok {
		p.core.setCellBorders(p.chkBorders.Checked())
	}
	labelMax := measureMaxText(gtx, font.Normal, "Alive cells:", "Dead cells:", "Cell border:", "Theme:")
	return popoutLayout(gtx, func(gtx layout.Context) layout.Dimensions {
		dims := flexVertical(4,
			rigid(flexHorizontal(20,
				rigidLabel("Alive cells:", text.End, 0, labelMax),
				rigid(func(gtx layout.Context) layout.Dimensions {
					dims := p.alive.Layout(gtx)
					p.alive.LayoutDropdown(gtx)
					return dims
				}),
			)),
			rigid(flexHorizontal(20,
				rigidLabel("Dead cells:", text.End, 0, labelMax),
				rigid(func(gtx layout.Context) layout.Dimensions {
					dims := p.dead.Layout(gtx)
					p.dead.LayoutDropdown(gtx)
					return dims
				}),
			)),
			rigid(flexHorizontal(20,
				rigidLabel("Cell border:", text.End, 0, labelMax),
				rigid(func(gtx layout.Context) layout.Dimensions {
					dims := p.border.Layout(gtx)
					p.border.LayoutDropdown(gtx)
					return dims
				}),
			)),
			rigid(flexHorizontal(20,
				rigidLabel(" ", text.End, 0, labelMax),
				rigid(p.chkBorders.Layout),
			)),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Point{Y: 8}}
			}),
			rigid(flexHorizontal(20,
				rigidLabel("Theme:", text.End, 0, labelMax),
				rigid(func(gtx layout.Context) layout.Dimensions {
					dims := p.selectTheme.Layout(gtx)
					p.selectTheme.LayoutDropdown(gtx)
					return dims
				}),
				//rigid(p.selectTheme.Layout),
			)),
		)(gtx)
		return dims
	})
}
