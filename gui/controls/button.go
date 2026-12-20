package controls

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image/color"
)

func NewButton(theme *material.Theme, label string) *Button {
	b := &Button{
		label: label,
		theme: theme,
	}
	return b
}

type Button struct {
	label      string
	theme      *material.Theme
	clickable  widget.Clickable
	background *color.NRGBA
}

func (b *Button) Layout(gtx layout.Context) layout.Dimensions {
	s := material.Button(b.theme, &b.clickable, b.label)
	s.Inset = layout.Inset{Bottom: 2, Left: 4, Right: 4}
	s.TextSize = b.theme.TextSize
	if b.background != nil {
		s.Background = *b.background
	} else if b.IsFocused(gtx) || b.clickable.Hovered() {
		s.Color = b.theme.ContrastFg
		s.Background = b.theme.ContrastBg
	} else {
		s.Color = Style.BackgroundColor
		s.Background = Style.ButtonColor
	}
	return s.Layout(gtx)
}

func (b *Button) Clicked(gtx layout.Context) bool {
	return b.clickable.Clicked(gtx)
}

func (b *Button) IsFocused(gtx layout.Context) bool {
	return gtx.Focused(&b.clickable)
}

func (b *Button) SetFocused(gtx layout.Context) {
	gtx.Execute(key.FocusCmd{Tag: &b.clickable})
}

func (b *Button) BackgroundColor(c color.NRGBA) *Button {
	b.background = &c
	return b
}

func (b *Button) GetLabel() string {
	return b.label
}

func (b *Button) Label(label string) *Button {
	b.label = label
	return b
}
