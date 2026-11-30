package controls

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"math"
)

func NewSlider(theme *material.Theme, axis layout.Axis, initial float32) *Slider {
	float := &widget.Float{Value: initial}
	return &Slider{
		theme:         theme,
		value:         float,
		Axis:          axis,
		focusable:     true,
		fingerSize:    theme.FingerSize,
		increment:     0.01,
		pageIncrement: 0.1,
		trackWidth:    2,
		thumbSize:     6,
	}
}

type Slider struct {
	theme         *material.Theme
	value         *widget.Float
	Axis          layout.Axis
	fingerSize    unit.Dp
	square        bool
	focusable     bool
	focused       bool
	onSubmitFn    func(float32)
	increment     float32
	pageIncrement float32
	bgDrawer      func(gtx layout.Context, dims image.Rectangle) image.Image
	bgImage       image.Image
	wrapAround    bool
	trackWidth    unit.Dp
	markersMinor  int
	markersMajor  int
	steps         int
	thumbSize     unit.Dp
}

func (s *Slider) TrackSize(wd int) *Slider {
	s.trackWidth = unit.Dp(max(wd, 1))
	return s
}

func (s *Slider) ThumbSize(sz unit.Dp) *Slider {
	if sz > 0 {
		s.thumbSize = sz
	}
	return s
}

func (s *Slider) Markers(minor, major int) *Slider {
	s.markersMinor, s.markersMajor = minor, major
	return s
}

func (s *Slider) LockSteps(steps int) *Slider {
	s.steps = steps
	if s.steps > 0 {
		s.increment = 1.0 / float32(s.steps)
	}
	return s
}

func (s *Slider) OnSubmit(fn func(float32)) *Slider {
	s.onSubmitFn = fn
	return s
}

func (s *Slider) Focusable(on bool) *Slider {
	s.focusable = on
	return s
}

func (s *Slider) Square() *Slider {
	s.square = true
	return s
}

func (s *Slider) Increments(i, pg float32) *Slider {
	s.increment, s.pageIncrement = i, pg
	return s
}

func (s *Slider) Layout(gtx layout.Context) layout.Dimensions {
	tr := gtx.Dp(s.thumbSize)
	trackWidth := gtx.Dp(s.trackWidth)
	axis := s.Axis
	minLength := tr + 3*tr + tr // keep a minimum length so that the track is always visible
	// try to expand to finger size, but only if the constraints allow for it...
	touchSizePx := min(gtx.Dp(s.fingerSize), axis.Convert(gtx.Constraints.Max).Y)
	sizeMain := max(axis.Convert(gtx.Constraints.Min).X, minLength)
	sizeCross := max(2*tr, touchSizePx)
	size := axis.Convert(image.Pt(sizeMain, sizeCross))

	// define the clipping area and register the tag
	stack := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	event.Op(gtx.Ops, s)

	o := axis.Convert(image.Pt(tr, 0))
	trans := op.Offset(o).Push(gtx.Ops)
	gtx.Constraints.Min = axis.Convert(image.Pt(sizeMain-2*tr, sizeCross))
	dims := s.value.Layout(gtx, axis, s.thumbSize)
	gtx.Constraints.Min = gtx.Constraints.Min.Add(axis.Convert(image.Pt(0, sizeCross)))
	thumbPos := tr + int(s.value.Value*float32(axis.Convert(dims.Size).X))
	trans.Pop()
	rect := func(minx, miny, maxx, maxy int) image.Rectangle {
		r := image.Rect(minx, miny, maxx, maxy)
		if axis == layout.Vertical {
			r.Max.X, r.Min.X = sizeMain-r.Min.X, sizeMain-r.Max.X
		}
		r.Min = axis.Convert(r.Min)
		r.Max = axis.Convert(r.Max)
		return r
	}
	clr := Style.ButtonColor
	if s.focused {
		clr = s.theme.Palette.ContrastBg
	}
	if s.bgDrawer != nil {
		if s.bgImage == nil || s.bgImage.Bounds().Dx() != size.X || s.bgImage.Bounds().Dy() != size.Y {
			s.bgImage = s.bgDrawer(gtx, image.Rectangle{Max: size})
		}
		if s.bgImage != nil {
			paint.NewImageOp(s.bgImage).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}
	} else {
		// draw track before thumb...
		track := rect(
			tr, sizeCross/2-trackWidth/2,
			thumbPos, sizeCross/2+trackWidth/2,
		)
		paint.FillShape(gtx.Ops, clr, clip.Rect(track).Op())
		// draw track after thumb....
		track = rect(
			thumbPos, axis.Convert(track.Min).Y,
			sizeMain-tr, axis.Convert(track.Max).Y,
		)
		paint.FillShape(gtx.Ops, Style.BorderColor, clip.Rect(track).Op())
		if s.markersMinor > 0 {
			markerWidth := gtx.Dp(1)
			markerLenMajor := max((sizeCross/2)-trackWidth-6, 8)
			markerLenMinor := markerLenMajor / 2
			minor := s.markersMinor
			major := s.markersMajor
			if major == 0 {
				markerLenMinor = markerLenMajor
			}
			for n := range minor + 1 {
				markerLength := markerLenMinor
				if major > 0 && n*major%minor == 0 {
					markerLength = markerLenMajor
				}
				// calculate marker position...
				x := tr + (sizeMain-2*tr)*n/minor
				// position below the track (horizontal)
				// or to the right of the track (vertical)...
				marker := rect(
					x-markerWidth/2,
					sizeCross/2+trackWidth/2+gtx.Dp(2),
					x+(markerWidth+1)/2,
					sizeCross/2+trackWidth/2+gtx.Dp(2)+markerLength,
				)
				paint.FillShape(gtx.Ops, Style.DarkBorder, clip.Rect(marker).Op())
			}
		}
	}
	// draw thumb...
	pt := image.Pt(thumbPos, sizeCross/2)
	if s.square {
		wrr := gtx.Dp(2)
		thumb := rect(
			pt.X-4, pt.Y-tr,
			pt.X+4, pt.Y+tr,
		)
		paint.FillShape(gtx.Ops,
			Style.BorderColor,
			clip.Stroke{
				Path:  clip.UniformRRect(thumb, wrr).Path(gtx.Ops),
				Width: float32(wrr),
			}.Op(),
		)
	} else {
		thumb := rect(
			pt.X-tr, pt.Y-tr,
			pt.X+tr, pt.Y+tr,
		)
		paint.FillShape(gtx.Ops, clr, clip.Ellipse(thumb).Op(gtx.Ops))
	}
	if s.focused {
		// draw focus rect...
		bc, bt := Style.bordering(true)
		widget.Border{Color: bc, CornerRadius: 3, Width: bt}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: size}
		})
	}
	// end...
	pointer.CursorPointer.Add(gtx.Ops)
	stack.Pop()
	return layout.Dimensions{Size: size}
}

func (s *Slider) snap() {
	if s.steps <= 0 {
		return
	}
	if sv := float32(math.Round(float64(s.value.Value)*float64(s.steps))) / float32(s.steps); sv != s.value.Value {
		s.value.Value = sv
	}
}

func (s *Slider) Update(gtx layout.Context) bool {
	changed := s.value.Update(gtx)
	scroll := int(1 / s.increment)
	filters := []event.Filter{
		pointer.Filter{Target: s, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -scroll, Max: scroll},
			ScrollY: pointer.ScrollRange{Min: -scroll, Max: scroll},
		},
	}
	if s.focusable {
		filters = append(filters, key.FocusFilter{Target: s})
	}
	if s.focused {
		filters = append(filters,
			key.Filter{Focus: s, Name: key.NameUpArrow},
			key.Filter{Focus: s, Name: key.NameLeftArrow},
			key.Filter{Focus: s, Name: key.NameDownArrow},
			key.Filter{Focus: s, Name: key.NameRightArrow},
			key.Filter{Focus: s, Name: "-"},
			key.Filter{Focus: s, Name: "+", Optional: key.ModShift},
			key.Filter{Focus: s, Name: key.NameHome},
			key.Filter{Focus: s, Name: key.NameEnd},
			key.Filter{Focus: s, Name: key.NamePageUp},
			key.Filter{Focus: s, Name: key.NamePageDown},
			key.Filter{Focus: s, Name: key.NameReturn},
			key.Filter{Focus: s, Name: key.NameEnter},
		)
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case pointer.Event:
			switch ev.Kind {
			case pointer.Press:
				if s.focusable {
					gtx.Execute(key.FocusCmd{Tag: s})
				}
			case pointer.Scroll:
				switch {
				case s.Axis == layout.Horizontal && int(ev.Scroll.Y) == 0:
					changed = true
					if ev.Scroll.X < 0 {
						s.decrementBy(s.increment)
					} else {
						s.incrementBy(s.increment)
					}
				case s.Axis == layout.Vertical && int(ev.Scroll.X) == 0:
					changed = true
					if ev.Scroll.Y < 0 {
						s.incrementBy(s.increment)
					} else {
						s.decrementBy(s.increment)
					}
				}
			}
		case key.FocusEvent:
			if s.focusable {
				s.focused = ev.Focus
			}
		case key.Event:
			if ev.State != key.Press {
				continue
			}
			switch ev.Name {
			case key.NameDownArrow, key.NameLeftArrow, "-":
				s.decrementBy(s.increment)
				changed = true
			case key.NameUpArrow, key.NameRightArrow, "+":
				s.incrementBy(s.increment)
				changed = true
			case key.NamePageUp:
				s.incrementBy(s.pageIncrement)
				changed = true
			case key.NamePageDown:
				s.decrementBy(s.pageIncrement)
				changed = true
			case key.NameHome:
				s.value.Value = 0
				changed = true
			case key.NameEnd:
				s.value.Value = 1
				changed = true
			case key.NameEnter, key.NameReturn:
				if s.onSubmitFn != nil {
					s.onSubmitFn(s.value.Value)
				}
			}
		}
	}
	s.snap()
	return changed
}

func (s *Slider) incrementBy(amount float32) {
	if s.wrapAround {
		s.value.Value += amount
		if s.value.Value > 1 {
			s.value.Value--
		}
	} else {
		s.value.Value = min(1, s.value.Value+amount)
	}
}

func (s *Slider) decrementBy(amount float32) {
	if s.wrapAround {
		s.value.Value -= amount
		if s.value.Value < 0 {
			s.value.Value++
		}
	} else {
		s.value.Value = max(0, s.value.Value-amount)
	}
}

func (s *Slider) Value() float32 {
	return s.value.Value
}

func (s *Slider) SetValue(v float32) {
	s.value.Value = min(1, v)
	s.snap()
}

func (s *Slider) IsFocused(gtx layout.Context) bool {
	return gtx.Focused(s)
}

func (s *Slider) SetFocused(gtx layout.Context) {
	if s.focusable {
		gtx.Execute(key.FocusCmd{Tag: s})
	}
}
