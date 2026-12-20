package controls

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

func NewCheckBox(theme *material.Theme, label string, initial bool) *Checkbox {
	return &Checkbox{
		theme: theme,
		Label: label,
		value: &widget.Bool{Value: initial},
	}
}

type Checkbox struct {
	theme *material.Theme
	Label string
	value *widget.Bool
}

func (c *Checkbox) Layout(gtx layout.Context) layout.Dimensions {
	s := material.CheckBox(c.theme, c.value, c.Label)
	s.TextSize = c.theme.TextSize
	s.Size = gtx.Metric.SpToDp(c.theme.TextSize) + 2
	return s.Layout(gtx)
}

func (c *Checkbox) Update(gtx layout.Context) bool {
	return c.value.Update(gtx)
}

func (c *Checkbox) IsFocused(gtx layout.Context) bool {
	return gtx.Focused(c.value)
}

func (c *Checkbox) SetFocused(gtx layout.Context) {
	gtx.Execute(key.FocusCmd{Tag: c.value})
}

func (c *Checkbox) Checked() bool {
	return c.value.Value
}

func (c *Checkbox) SetChecked(b bool) {
	c.value.Value = b
}
