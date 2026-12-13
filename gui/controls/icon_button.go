package controls

import (
	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"image"
	"image/color"
)

func NewIconButton(img image.Image, size unit.Sp) *IconButton {
	return &IconButton{
		image:           img,
		size:            size,
		borderThickness: 1,
		borderRadius:    3,
		borderColor:     Style.BorderColor,
	}
}

type IconButton struct {
	clickable       Clickable
	fClickable      widget.Clickable
	image           image.Image
	size            unit.Sp
	absSize         image.Point
	focusable       bool
	border          bool
	borderThickness unit.Dp
	borderRadius    unit.Dp
	borderColor     color.NRGBA
	padTop          unit.Dp
	padLeft         unit.Dp
	padBottom       unit.Dp
	padRight        unit.Dp
}

func (b *IconButton) Layout(gtx layout.Context) layout.Dimensions {
	size := image.Point{}
	switch {
	case b.absSize.X > 0 && b.absSize.Y > 0:
		size.X, size.Y = b.absSize.X, b.absSize.Y
	case b.size == 0:
		wh := gtx.Constraints.Max.Y
		size.X, size.Y = wh, wh
	case b.size < 0:
		wh := gtx.Constraints.Max.Y - gtx.Sp(0-b.size)
		size.X, size.Y = wh, wh
	default:
		wh := gtx.Sp(b.size)
		size.X, size.Y = wh, wh
	}
	r := b.image.Bounds()
	padded := b.padTop != 0 || b.padLeft != 0 || b.padBottom != 0 || b.padRight != 0
	switch {
	case b.focusable && b.border && padded:
		return b.fClickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return widget.Border{Color: b.borderColor, CornerRadius: b.borderRadius, Width: b.borderThickness}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if gtx.Focused(&b.fClickable) {
					paint.FillShape(gtx.Ops, Style.SelectedFocusedColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				} else if b.fClickable.Hovered() {
					paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				}
				return layout.Inset{Top: b.padTop, Left: b.padLeft, Bottom: b.padBottom, Right: b.padRight}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					imgSize := image.Point{
						X: size.X - gtx.Dp(b.padLeft) - gtx.Dp(b.padRight),
						Y: size.Y - gtx.Dp(b.padTop) - gtx.Dp(b.padBottom),
					}
					defer op.Affine(
						f32.Affine2D{}.Scale(
							f32.Point{X: 0, Y: 0},
							f32.Point{X: float32(imgSize.X) / float32(r.Dx()), Y: float32(imgSize.Y) / float32(r.Dy())}),
					).Push(gtx.Ops).Pop()
					paint.NewImageOp(b.image).Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					return layout.Dimensions{Size: imgSize}
				})
			})
		})
	case b.focusable && b.border:
		return b.fClickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return widget.Border{Color: b.borderColor, CornerRadius: b.borderRadius, Width: b.borderThickness}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if gtx.Focused(&b.fClickable) {
					paint.FillShape(gtx.Ops, Style.SelectedFocusedColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				} else if b.fClickable.Hovered() {
					paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				}
				defer op.Affine(
					f32.Affine2D{}.Scale(
						f32.Point{X: 0, Y: 0},
						f32.Point{X: float32(size.X) / float32(r.Dx()), Y: float32(size.Y) / float32(r.Dy())}),
				).Push(gtx.Ops).Pop()
				paint.NewImageOp(b.image).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				return layout.Dimensions{Size: size}
			})
		})
	case b.focusable:
		return b.fClickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if gtx.Focused(&b.fClickable) {
				paint.FillShape(gtx.Ops, Style.SelectedFocusedColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
			} else if b.fClickable.Hovered() {
				paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
			}
			defer op.Affine(
				f32.Affine2D{}.Scale(
					f32.Point{X: 0, Y: 0},
					f32.Point{X: float32(size.X) / float32(r.Dx()), Y: float32(size.Y) / float32(r.Dy())}),
			).Push(gtx.Ops).Pop()
			paint.NewImageOp(b.image).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			return layout.Dimensions{Size: size}
		})
	case b.border && padded:
		return b.clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return widget.Border{Color: b.borderColor, CornerRadius: b.borderRadius, Width: b.borderThickness}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if b.clickable.Hovered() {
					paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				}
				return layout.Inset{Top: b.padTop, Left: b.padLeft, Bottom: b.padBottom, Right: b.padRight}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					imgSize := image.Point{
						X: size.X - gtx.Dp(b.padLeft) - gtx.Dp(b.padRight),
						Y: size.Y - gtx.Dp(b.padTop) - gtx.Dp(b.padBottom),
					}
					defer op.Affine(
						f32.Affine2D{}.Scale(
							f32.Point{X: 0, Y: 0},
							f32.Point{X: float32(imgSize.X) / float32(r.Dx()), Y: float32(imgSize.Y) / float32(r.Dy())}),
					).Push(gtx.Ops).Pop()
					paint.NewImageOp(b.image).Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					return layout.Dimensions{Size: imgSize}
				})
			})
		})
	case b.border:
		return b.clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return widget.Border{Color: b.borderColor, CornerRadius: b.borderRadius, Width: b.borderThickness}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if b.clickable.Hovered() {
					paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(b.borderRadius)).Op(gtx.Ops))
				}
				defer op.Affine(
					f32.Affine2D{}.Scale(
						f32.Point{X: 0, Y: 0},
						f32.Point{X: float32(size.X) / float32(r.Dx()), Y: float32(size.Y) / float32(r.Dy())}),
				).Push(gtx.Ops).Pop()
				paint.NewImageOp(b.image).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				return layout.Dimensions{Size: size}
			})
		})
	default:
		return b.clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			defer op.Affine(
				f32.Affine2D{}.Scale(
					f32.Point{X: 0, Y: 0},
					f32.Point{X: float32(size.X) / float32(r.Dx()), Y: float32(size.Y) / float32(r.Dy())}),
			).Push(gtx.Ops).Pop()
			paint.NewImageOp(b.image).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			return layout.Dimensions{Size: size}
		})
	}
}

func (b *IconButton) Focusable(on bool) *IconButton {
	b.focusable = on
	return b
}

func (b *IconButton) Border(on bool, clr *color.NRGBA, thickness unit.Dp, radius unit.Dp) *IconButton {
	b.border = on
	if clr != nil {
		b.borderColor = *clr
	} else {
		b.borderColor = Style.BorderColor
	}
	b.borderThickness = max(thickness, 1)
	b.borderRadius = radius
	return b
}

func (b *IconButton) Padding(top, left, bottom, right unit.Dp) *IconButton {
	b.padTop, b.padLeft, b.padBottom, b.padRight = top, left, bottom, right
	return b
}

func (b *IconButton) AbsSize(sz image.Point) *IconButton {
	b.absSize = sz
	return b
}

func (b *IconButton) SetImage(img image.Image) *IconButton {
	b.image = img
	return b
}

func (b *IconButton) IsFocused(gtx layout.Context) bool {
	if b.focusable {
		return gtx.Focused(&b.fClickable)
	}
	return false
}

func (b *IconButton) SetFocused(gtx layout.Context) {
	if b.focusable {
		gtx.Execute(key.FocusCmd{Tag: &b.fClickable})
	}
}

func (b *IconButton) Clicked(gtx layout.Context) bool {
	if b.focusable {
		return b.fClickable.Clicked(gtx)
	}
	return b.clickable.Clicked(gtx)
}
