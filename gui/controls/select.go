package controls

import (
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"slices"
)

type Select[T any] struct {
	theme        *material.Theme
	clickable    *widget.Clickable
	selected     int
	dropdownRows int
	maxWidth     int
	btnUp        Clickable
	btnDown      Clickable
	list         widget.List
	listStyle    material.ListStyle
	wrap         bool
	openable     bool
	opened       bool
	items        []T
	labeller     func(T) string
	rowClicks    []Clickable
	dims         layout.Dimensions
	onChangeFn   func(index int)
	dropdownUp   bool
}

func NewSelect[T any](theme *material.Theme, maxWidth int, items []T, onChange func(index int), labeller func(T) string) *Select[T] {
	result := &Select[T]{
		theme:        theme,
		clickable:    &widget.Clickable{},
		labeller:     labeller,
		openable:     true,
		dropdownRows: 10,
		maxWidth:     maxWidth,
		items:        items,
		onChangeFn:   onChange,
	}
	result.listStyle = material.List(theme, &result.list)
	if labeller == nil {
		result.labeller = func(item T) string {
			return defaultLabeller(item)
		}
	}
	return result
}

func (i *Select[T]) MaxRows(r int) *Select[T] {
	i.dropdownRows = max(r, 1)
	return i
}

func (i *Select[T]) Openable(on bool) *Select[T] {
	i.openable = on
	return i
}

func (i *Select[T]) Wrap(on bool) *Select[T] {
	i.wrap = on
	return i
}

func (i *Select[T]) Direction(up bool) *Select[T] {
	i.dropdownUp = up
	return i
}

func (i *Select[T]) Selected() int {
	return i.selected
}

func (i *Select[T]) SelectedValue() T {
	var result T
	if i.selected >= 0 && i.selected < len(i.items) {
		result = i.items[i.selected]
	}
	return result
}

func (i *Select[T]) SetSelected(selected int) {
	i.selected = min(max(selected, 0), len(i.items)-1)
	i.ensureVisible()
}

func (i *Select[T]) SetSelectedValue(selected string) {
	idx := slices.IndexFunc(i.items, func(item T) bool {
		return i.labeller(item) == selected
	})
	i.selected = min(max(idx, 0), len(i.items)-1)
	i.ensureVisible()
}

func (i *Select[T]) SetFocused(gtx layout.Context) {
	gtx.Execute(key.FocusCmd{Tag: i.clickable})
}

func (i *Select[T]) IsFocused(gtx layout.Context) bool {
	return gtx.Focused(i.clickable)
}

func (i *Select[T]) CurrentItem() *T {
	if i.selected >= 0 && i.selected < len(i.items) {
		return &i.items[i.selected]
	}
	return nil
}

func (i *Select[T]) Text() string {
	if i.selected >= 0 && i.selected < len(i.items) {
		return i.labeller(i.items[i.selected])
	}
	return ""
}

func (i *Select[T]) Items() []T {
	return slices.Clone(i.items)
}

func (i *Select[T]) Len() int {
	return len(i.items)
}

func (i *Select[T]) ResetItems(items []T) {
	i.items = items
	i.selected = min(i.selected, len(i.items)-1)
	i.ensureVisible()
}

func (i *Select[T]) Layout(gtx layout.Context) layout.Dimensions {
	udClick := false
	if i.btnUp.Clicked(gtx) {
		udClick = true
		i.updateSelected(gtx, i.selected-1)
		i.SetFocused(gtx)
	}
	if i.btnDown.Clicked(gtx) {
		udClick = true
		i.updateSelected(gtx, i.selected+1)
		i.SetFocused(gtx)
	}
	if i.clickable.Clicked(gtx) {
		if !udClick && gtx.Focused(i.clickable) {
			i.opened = !i.opened
		}
		gtx.Execute(key.FocusCmd{Tag: i.clickable})
	}
	i.update(gtx)
	if i.opened && !gtx.Focused(i.clickable) {
		i.opened = false
	}
	bc, bt := Style.bordering(i.IsFocused(gtx))
	ht := measureText(gtx, i.theme, "Xy").Size.Y
	var maxWidth int
	if i.maxWidth <= 0 {
		labels := make([]string, len(i.items))
		for n, item := range i.items {
			labels[n] = i.labeller(item)
		}
		maxWidth = measureMaxText(gtx, i.theme, labels...)
	} else {
		maxWidth = measureText(gtx, i.theme, "\u2003").Size.X * i.maxWidth
	}
	i.dims = i.clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return widget.Border{Color: bc, CornerRadius: 3, Width: bt}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			bw := 0
			dims := layout.Inset{Top: 2, Bottom: 3, Left: 4, Right: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = maxWidth + ht + 4
				return layout.Flex{Gap: 0, Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = maxWidth, maxWidth
						gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = ht, ht
						var txt string
						if i.selected >= 0 && i.selected < len(i.items) {
							txt = i.labeller(i.items[i.selected])
						}
						lbl := material.Label(i.theme, i.theme.TextSize, txt)
						lbl.MaxLines = 1
						lbl.Layout(gtx)
						return layout.Dimensions{Size: image.Point{X: maxWidth + 4, Y: ht}}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = ht, ht
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = ht, ht
						bw = i.upDownSpinner(gtx, ht)
						return layout.Dimensions{Size: image.Point{X: bw, Y: ht}}
					}),
				)
			})
			bl := dims.Size.X - bw - gtx.Dp(2)
			paint.FillShape(gtx.Ops, Style.BorderColor, clip.Rect{Min: image.Point{X: bl}, Max: image.Point{X: bl + gtx.Dp(1), Y: dims.Size.Y}}.Op())
			return dims
		})
	})
	return i.dims
}

func (i *Select[T]) upDownSpinner(gtx layout.Context, ht int) int {
	// width is half the height plus the inset...
	halfHt := (ht + 1) / 2
	inset := gtx.Dp(2)
	width := halfHt + (inset * 2)
	size := image.Point{X: halfHt, Y: halfHt}
	al := float32(inset)
	ar := al + float32(halfHt-inset)
	ah := ((ar - al) / 2) + float32(inset)
	// shift everything across to allow for border
	dp1 := float32(gtx.Dp(1))
	al, ar, ah = al+dp1, ar+dp1, ah+dp1
	layout.Flex{Gap: 0, Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max, gtx.Constraints.Min = size, size
			if i.btnUp.Hovered() {
				paint.FillShape(gtx.Ops, Style.SelectedColor, clip.Rect{Max: image.Point{X: size.X + inset*2, Y: size.Y}}.Op())
			}
			return i.btnUp.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				var p clip.Path
				p.Begin(gtx.Ops)
				p.MoveTo(f32.Point{X: ah, Y: float32(inset)})
				p.LineTo(f32.Point{X: al, Y: float32(size.Y - inset)})
				p.LineTo(f32.Point{X: ar, Y: float32(size.Y - inset)})
				p.Close()
				paint.FillShape(gtx.Ops, Style.ForegroundColor, clip.Outline{Path: p.End()}.Op())
				return layout.Dimensions{Size: size}
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max, gtx.Constraints.Min = size, size
			if i.btnDown.Hovered() {
				paint.FillShape(gtx.Ops, Style.SelectedColor, clip.Rect{Max: image.Point{X: size.X + inset*2, Y: size.Y}}.Op())
			}
			return i.btnDown.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				var p clip.Path
				p.Begin(gtx.Ops)
				p.MoveTo(f32.Point{X: al, Y: float32(inset)})
				p.LineTo(f32.Point{X: ar, Y: float32(inset)})
				p.LineTo(f32.Point{X: ah, Y: float32(size.Y - inset)})
				p.Close()
				paint.FillShape(gtx.Ops, Style.ForegroundColor, clip.Outline{Path: p.End()}.Op())
				return layout.Dimensions{Size: size}
			})
		}),
	)
	return width
}

func (i *Select[T]) updateSelected(gtx layout.Context, newValue int) {
	was := i.selected
	if i.wrap {
		switch {
		case newValue < 0:
			i.selected = len(i.items) - 1
		case newValue >= len(i.items):
			i.selected = 0
		default:
			i.selected = newValue
		}
	} else {
		i.selected = min(max(newValue, 0), len(i.items)-1)
	}
	if i.selected != was {
		i.ensureVisible()
		if i.onChangeFn != nil {
			i.onChangeFn(i.selected)
		}
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (i *Select[T]) update(gtx layout.Context) {
	filters := []event.Filter{
		pointer.Filter{Target: i.clickable, Kinds: pointer.Press | pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6},
		},
	}
	if i.IsFocused(gtx) {
		filters = append(filters,
			key.Filter{Focus: i.clickable, Name: key.NameEnter},
			key.Filter{Focus: i.clickable, Name: key.NameReturn},
			key.Filter{Focus: i.clickable, Name: key.NameUpArrow},
			key.Filter{Focus: i.clickable, Name: key.NameDownArrow},
			key.Filter{Focus: i.clickable, Name: key.NameHome},
			key.Filter{Focus: i.clickable, Name: key.NameEnd},
			key.Filter{Focus: i.clickable, Name: key.NamePageUp},
			key.Filter{Focus: i.clickable, Name: key.NamePageDown},
		)
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch evt := ev.(type) {
		case pointer.Event:
			if evt.Kind == pointer.Scroll {
				if evt.Scroll.Y == 0 {
					i.updateSelected(gtx, i.selected-1)
				} else {
					i.updateSelected(gtx, i.selected+1)
				}
			}
		case key.Event:
			if evt.State != key.Press {
				continue
			}
			switch evt.Name {
			case key.NameEnter, key.NameReturn:
				i.opened = !i.opened
			case key.NameUpArrow:
				i.updateSelected(gtx, i.selected-1)
			case key.NameDownArrow:
				i.updateSelected(gtx, i.selected+1)
			case key.NameHome:
				i.updateSelected(gtx, 0)
			case key.NameEnd:
				i.updateSelected(gtx, len(i.items)-1)
			case key.NamePageUp:
				i.updateSelected(gtx, i.selected-i.dropdownRows)
			case key.NamePageDown:
				i.updateSelected(gtx, i.selected+i.dropdownRows)
			}
		}
	}
}

func (i *Select[T]) ensureVisible() {
	if i.selected >= (i.list.Position.First + i.list.Position.Count - 1) {
		i.list.ScrollTo(i.selected)
	}
	if i.selected < i.list.Position.First {
		i.list.ScrollTo(i.selected)
	}
}

func (i *Select[T]) LayoutDropdown(gtx layout.Context) {
	if i.openable && i.opened && len(i.items) > 0 {
		rowDims := measureText(gtx, i.theme, "Xy")
		showRows := min(len(i.items), i.dropdownRows)
		height := rowDims.Size.Y * showRows
		width := i.dims.Size.X
		y := i.dims.Size.Y
		if i.dropdownUp {
			y = -height
		}
		stack := op.Offset(image.Point{X: 0, Y: y}).Push(gtx.Ops)
		layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				pgtx := gtx
				pgtx.Constraints.Min.X = width
				pgtx.Constraints.Max.X = width
				pgtx.Constraints.Min.Y = height
				pgtx.Constraints.Max.Y = height
				paint.FillShape(gtx.Ops, Style.BackgroundColor, clip.Rect{Max: image.Point{X: width, Y: height}}.Op())
				i.list.Axis = layout.Vertical
				if len(i.rowClicks) != len(i.items) {
					i.rowClicks = make([]Clickable, len(i.items))
				}
				fillAdj := 0
				if len(i.items) <= i.dropdownRows {
					i.listStyle.AnchorStrategy = material.Overlay
				} else {
					i.listStyle.AnchorStrategy = material.Occupy
					fillAdj = gtx.Dp(i.listStyle.Width())
				}
				listDims := i.listStyle.Layout(pgtx, len(i.items), func(gtx layout.Context, index int) layout.Dimensions {
					if index >= len(i.items) {
						return layout.Dimensions{}
					}
					lbl := i.labeller(i.items[index])
					for i.rowClicks[index].Clicked(gtx) {
						i.updateSelected(gtx, index)
						gtx.Execute(key.FocusCmd{Tag: i.clickable})
						i.opened = false
					}
					hovered := i.rowClicks[index].Hovered()
					return i.rowClicks[index].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						if index == i.selected {
							paint.FillShape(gtx.Ops, Style.SelectedColor, clip.Rect{Max: image.Point{X: width - fillAdj, Y: rowDims.Size.Y}}.Op())
						}
						if hovered {
							paint.FillShape(gtx.Ops, Style.ShadeColor, clip.Rect{Max: image.Point{X: width - fillAdj, Y: rowDims.Size.Y}}.Op())
						}
						gtx.Constraints.Min.X = pgtx.Constraints.Max.X
						return layout.Inset{Left: 3, Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							lb := material.Label(i.theme, i.theme.TextSize, lbl)
							lb.MaxLines = 1
							return lb.Layout(gtx)
						})
					})
				})
				borders(pgtx, layout.Dimensions{
					Size:     image.Point{X: width, Y: height},
					Baseline: 0,
				}, Style.BorderColor, true, true, true, true)
				return listDims
			}),
		)
		stack.Pop()
	}
}
