package controls

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"strings"
)

type Editor struct {
	theme      *material.Theme
	monospaced bool
	editor     widget.Editor
	onChangeFn func(text string, gtx layout.Context)
	showLines  int
	fontSize   float32
}

func NewEditor(theme *material.Theme, fn func(text string, gtx layout.Context)) *Editor {
	return &Editor{
		theme:      theme,
		onChangeFn: fn,
		editor: widget.Editor{
			Alignment:  text.Start,
			SingleLine: false,
			Submit:     false,
		},
	}
}

func (i *Editor) ReadOnly(ro bool) *Editor {
	i.editor.ReadOnly = ro
	return i
}

func (i *Editor) MaxShowLines(n int) *Editor {
	i.showLines = n
	return i
}

func (i *Editor) FontSize(n float32) *Editor {
	i.fontSize = n
	return i
}

func (i *Editor) Mono() *Editor {
	i.monospaced = true
	return i
}

func (i *Editor) SetText(text string) {
	if text != i.editor.Text() {
		i.editor.SetText(strings.ReplaceAll(text, "\t", "    "))
	}
}

func (i *Editor) Text() string {
	return i.editor.Text()
}

func (i *Editor) SetFocused(gtx layout.Context) {
	gtx.Execute(key.FocusCmd{Tag: &i.editor})
}

func (i *Editor) IsFocused(gtx layout.Context) bool {
	return gtx.Focused(&i.editor)
}

func (i *Editor) Layout(gtx layout.Context) layout.Dimensions {
	i.Update(gtx)
	bc, bt := Style.bordering(i.IsFocused(gtx))
	return widget.Border{Color: bc, CornerRadius: 3, Width: bt}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 2, Bottom: 2, Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if i.showLines > 0 {
				sz := measureText(gtx, i.theme, "Xy").Size.Y
				if i.fontSize > 0 {
					sz = int(float32(sz) * i.fontSize)
				}
				gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = sz*i.showLines, sz*i.showLines
			}
			es := material.Editor(i.theme, &i.editor, "")
			if i.fontSize > 0 {
				es.TextSize = unit.Sp(float32(i.theme.TextSize) * i.fontSize)
			}
			if i.monospaced && Style.MonoFont != nil {
				es.Font = *Style.MonoFont
			}
			return es.Layout(gtx)
		})
	})
}

func (i *Editor) Update(gtx layout.Context) {
	for {
		ev, ok := i.editor.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			if i.onChangeFn != nil {
				i.onChangeFn(i.editor.Text(), gtx)
			}
		}
	}
}
