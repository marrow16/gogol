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
)

func NewIconButton(img image.Image, size unit.Sp) *IconButton {
	return &IconButton{
		image: img,
		size:  size,
	}
}

type IconButton struct {
	clickable  Clickable
	fClickable widget.Clickable
	image      image.Image
	size       unit.Sp
	absSize    image.Point
	focusable  bool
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
	if b.focusable {
		return b.fClickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if gtx.Focused(&b.fClickable) {
				paint.FillShape(gtx.Ops, Style.SelectedFocusedColor, clip.UniformRRect(image.Rectangle{Max: size}, 0).Op(gtx.Ops))
			} else if b.fClickable.Hovered() {
				paint.FillShape(gtx.Ops, Style.ShadeColor, clip.UniformRRect(image.Rectangle{Max: size}, 0).Op(gtx.Ops))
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
	}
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

func (b *IconButton) Focusable(on bool) *IconButton {
	b.focusable = on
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
