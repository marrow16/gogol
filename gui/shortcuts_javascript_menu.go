package gui

import (
	"errors"
	"fmt"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/dop251/goja"
	"github.com/marrow16/gogol/gui/controls"
	"image"
)

const separatorOption = "--"

func newShortcutPromptMenu(c *Core, rt *goja.Runtime, prompt string, selected int, callback func(goja.FunctionCall) goja.Value, options ...string) (*shortcutPromptMenu, error) {
	if c.javascriptPromptsActive() {
		return nil, errors.New("prompt already active")
	}
	if len(prompt) == 0 {
		prompt = "Prompt"
	}
	options = cleanOptions(options)
	actualOptions := make([]string, 0, len(options))
	indices := make(map[int]int, len(options))
	length := 0
	for i, option := range options {
		if option != separatorOption {
			indices[i] = len(actualOptions)
			actualOptions = append(actualOptions, option)
			length++
		} else {
			indices[i] = -1
			length++
		}
	}
	if len(actualOptions) == 0 {
		// no items...
		return nil, errors.New("no options in menu")
	}
	result := &shortcutPromptMenu{
		core:             c,
		reply:            make(chan int),
		selected:         max(0, min(selected, len(actualOptions)-1)),
		prompt:           prompt,
		list:             widget.List{Axis: layout.Vertical},
		options:          actualOptions,
		optionClicks:     make([]controls.Clickable, len(actualOptions)),
		itemIndices:      indices,
		length:           length,
		rt:               rt,
		onChangeCallback: callback,
	}
	result.listStyle = material.List(theme, &result.list)
	result.listStyle.AnchorStrategy = material.Overlay
	result.wrapper = rt.ToValue(result)
	return result, nil
}

func cleanOptions(s []string) []string {
	result := make([]string, 0, len(s))
	for _, v := range s {
		if v != separatorOption || len(result) == 0 || result[len(result)-1] != separatorOption {
			result = append(result, v)
		}
	}
	for len(result) > 0 && result[0] == separatorOption {
		result = result[1:]
	}
	for len(result) > 0 && result[len(result)-1] == separatorOption {
		result = result[:len(result)-1]
	}
	return result
}

type shortcutPromptMenu struct {
	core             *Core
	wrapper          goja.Value
	reply            chan int
	prompt           string
	selected         int
	list             widget.List
	listStyle        material.ListStyle
	options          []string
	optionClicks     []controls.Clickable
	length           int
	itemIndices      map[int]int
	onChangeCallback func(goja.FunctionCall) goja.Value
	rt               *goja.Runtime
}

func (m *shortcutPromptMenu) wait() int {
	for {
		select {
		case reply, ok := <-m.reply:
			m.core.shortcutPromptMenu = nil
			if ok {
				return reply
			}
			return -1
		}
	}
}

func (m *shortcutPromptMenu) escape() {
	m.reply <- -1
}

func (m *shortcutPromptMenu) layout(gtx layout.Context) layout.Dimensions {
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameReturn},
			key.Filter{Name: key.NameEnter},
			key.Filter{Name: key.NameSpace},
			key.Filter{Name: key.NameUpArrow},
			key.Filter{Name: key.NameDownArrow},
			key.Filter{Name: key.NameHome},
			key.Filter{Name: key.NameEnd})
		if !ok {
			break
		}
		if kev, ok := ev.(key.Event); ok && kev.State == key.Press {
			wasSelected := m.selected
			switch kev.Name {
			case key.NameEnter, key.NameReturn, key.NameSpace:
				m.changed()
				m.reply <- m.selected
			case key.NameUpArrow:
				m.selected--
				if m.selected < 0 {
					m.selected = len(m.options) - 1
				}
			case key.NameDownArrow:
				m.selected++
				if m.selected >= len(m.options) {
					m.selected = 0
				}
			case key.NameHome:
				m.selected = 0
			case key.NameEnd:
				m.selected = len(m.options) - 1
			}
			if m.selected != wasSelected {
				m.changed()
			}
		}
	}
	macro := op.Record(gtx.Ops)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	itemHt := measureText(gtx, "Xy").Size.Y
	dims := m.listStyle.Layout(gtx, m.length, func(gtx layout.Context, index int) layout.Dimensions {
		idx := m.itemIndices[index]
		if idx == -1 {
			// separator...
			dims := measureText(gtx, "-")
			dims.Size.X = gtx.Constraints.Max.X
			dims.Size.Y = (dims.Size.Y * 2) / 3
			paint.FillShape(gtx.Ops, borderColor, clip.Rect{Min: image.Point{X: 0, Y: dims.Size.Y / 2}, Max: image.Point{X: dims.Size.X, Y: (dims.Size.Y / 2) + 1}}.Op())
			return dims
		}
		if m.optionClicks[idx].Clicked(gtx) {
			m.selected = idx
			m.changed()
			m.reply <- idx
		}
		if idx == m.selected {
			paint.FillShape(gtx.Ops, selectedFocusedColor, clip.Rect{Max: image.Point{X: gtx.Constraints.Max.X, Y: itemHt}}.Op())
		} else if m.optionClicks[idx].Hovered() {
			paint.FillShape(gtx.Ops, hoverColor, clip.Rect{Max: image.Point{X: gtx.Constraints.Max.X, Y: itemHt}}.Op())
		}
		return m.optionClicks[idx].Layout(gtx, inset(0, 0, 3, 3, label(m.options[idx])))
	})
	call := macro.Stop()
	paint.FillShape(gtx.Ops, backgroundColor, clip.Rect{Max: dims.Size}.Op())
	borders(gtx, dims, borderColor, true, true, false, true)
	call.Add(gtx.Ops)
	return dims
}

func (m *shortcutPromptMenu) changed() {
	defer func() {
		if r := recover(); r != nil {
			if m.core.shortcutErrorLogger != nil {
				m.core.shortcutErrorLogger.Error(fmt.Errorf("call js: %v", r), nil)
			}
		}
	}()
	if m.onChangeCallback != nil {
		m.onChangeCallback(goja.FunctionCall{This: goja.Undefined(), Arguments: []goja.Value{
			m.rt.ToValue(m.selected),
			m.rt.ToValue(m.options[m.selected]),
			m.wrapper,
		}})
	}
}

func (m *shortcutPromptMenu) Selected() int {
	return m.selected
}

func (m *shortcutPromptMenu) Select(i int) {
	if i >= 0 && i < len(m.options) {
		m.selected = i
	}
}

func (m *shortcutPromptMenu) OnChange(args ...any) any {
	if len(args) > 0 {
		switch vt := args[0].(type) {
		case nil:
			m.onChangeCallback = nil
		case func(goja.FunctionCall) goja.Value:
			m.onChangeCallback = vt
		}
	}
	return m.wrapper
}

func (m *shortcutPromptMenu) Activate() any {
	if !m.core.javascriptPromptsActive() {
		if !core.shortcutRunning {
			m.rt.Interrupt(nil)
			return nil
		}
		m.core.shortcutPromptMenu = m
		window.Invalidate()
		reply := m.wait()
		return reply
	} else if m.core.shortcutErrorLogger != nil {
		core.shortcutErrorLogger.Error(errors.New("prompt already active"), nil, jsCallInfo(m.rt, ".Activate()")...)
	}
	return nil
}
