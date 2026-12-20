package gui

import (
	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"image/color"
	"sync"
)

func (d *shortcutPromptDialog) ShowWindow(args ...any) {
	cfg := javascriptWindowConfig{
		autoSize:         false,
		top:              false,
		scrollVertical:   true,
		scrollHorizontal: false,
		size: dpDim{
			width:  400,
			height: 400,
		},
		padding:  dlgItemPadding{top: 8, left: 8, bottom: 8, right: 8},
		titleBar: true,
	}
	if len(args) > 0 {
		if m, ok := args[0].(map[string]any); ok {
			opts := jsItemDecoder(m)
			if wd, ok := opts.isDp("width"); ok && wd > 0 {
				cfg.size.width = wd
			}
			if ht, ok := opts.isDp("height"); ok && ht > 0 {
				cfg.size.height = ht
			}
			cfg.top = opts.bool("top", cfg.top)
			cfg.autoSize = opts.bool("autoSize", cfg.autoSize)
			cfg.scrollVertical = opts.bool("scrollVertical", cfg.scrollVertical)
			cfg.scrollHorizontal = opts.bool("scrollHorizontal", cfg.scrollHorizontal)
			cfg.hideScrollbars = opts.bool("hideScrollbars", cfg.hideScrollbars)
			cfg.overlayScrollbars = opts.bool("overlayScrollbars", cfg.overlayScrollbars)
			cfg.padding = opts.padding(cfg.padding.top)
			cfg.titleBar = opts.bool("titleBar", cfg.titleBar)
			if c := opts.color("background"); c != nil {
				cfg.background = c
			}
			if ms, ok := opts.object("maxSize"); ok {
				wd, wdOk := ms.isDp("width")
				ht, htOk := ms.isDp("height")
				if wdOk || htOk {
					cfg.maxSize = &dpDim{
						width:  1e6,
						height: 1e6,
					}
					ok = false
					if wdOk && wd > 0 {
						cfg.maxSize.width = wd
						ok = true
					}
					if htOk && ht > 0 {
						cfg.maxSize.height = ht
						ok = true
					}
					if !ok {
						cfg.maxSize = nil
					}
				}
			}
			if ms, ok := opts.object("minSize"); ok {
				wd, wdOk := ms.isDp("width")
				ht, htOk := ms.isDp("height")
				if wdOk || htOk {
					cfg.minSize = &dpDim{
						width:  1,
						height: 1,
					}
					ok = false
					if wdOk && wd > 0 {
						cfg.minSize.width = wd
						ok = true
					}
					if htOk && ht > 0 {
						cfg.minSize.height = ht
						ok = true
					}
					if !ok {
						cfg.minSize = nil
					}
				}
			}
		}
	}
	d.js.isRunning = func() bool {
		return true
	}
	javascriptWindows.show(d, cfg)
}

type javascriptWindowConfig struct {
	autoSize          bool
	top               bool
	size              dpDim
	scrollVertical    bool
	scrollHorizontal  bool
	hideScrollbars    bool
	overlayScrollbars bool
	padding           dlgItemPadding
	background        *color.NRGBA
	titleBar          bool
	minSize           *dpDim
	maxSize           *dpDim
}
type dpDim struct {
	width  unit.Dp
	height unit.Dp
}

type jsWindowsHolder struct {
	mutex   sync.Mutex
	windows map[string]*javascriptWindow
}

var javascriptWindows = &jsWindowsHolder{
	windows: make(map[string]*javascriptWindow),
}

func (jw *jsWindowsHolder) show(dlg *shortcutPromptDialog, cfg javascriptWindowConfig) {
	jw.mutex.Lock()
	defer jw.mutex.Unlock()
	w, exists := jw.windows[dlg.prompt]
	if !exists {
		w = &javascriptWindow{
			dlg:       dlg,
			title:     dlg.prompt,
			cfg:       cfg,
			scrollerY: &widget.List{Axis: layout.Vertical},
			scrollerX: &widget.List{Axis: layout.Horizontal},
		}
		w.listY = material.List(theme, w.scrollerY)
		w.listX = material.List(theme, w.scrollerX)
		if cfg.overlayScrollbars {
			w.listY.AnchorStrategy = material.Overlay
			w.listX.AnchorStrategy = material.Overlay
		}
		if cfg.hideScrollbars {
			w.listY.AnchorStrategy = material.Overlay
			w.listY.Track.Color = color.NRGBA{}
			w.listY.Indicator.Color = color.NRGBA{}
			w.listY.Indicator.HoverColor = color.NRGBA{}
			w.listX.AnchorStrategy = material.Overlay
			w.listX.Track.Color = color.NRGBA{}
			w.listX.Indicator.Color = color.NRGBA{}
			w.listX.Indicator.HoverColor = color.NRGBA{}
		} else if cfg.scrollVertical && cfg.scrollHorizontal {
			w.listX.AnchorStrategy = material.Overlay
			w.listX.Track.Color = color.NRGBA{}
			w.listX.Indicator.Color = color.NRGBA{}
			w.listX.Indicator.HoverColor = color.NRGBA{}
		}
		jw.windows[dlg.prompt] = w
	}
	w.show()
}

func (jw *jsWindowsHolder) closed(w *javascriptWindow) {
	jw.mutex.Lock()
	delete(jw.windows, w.title)
	jw.mutex.Unlock()
}

type javascriptWindow struct {
	mutex      sync.Mutex
	window     *app.Window
	dlg        *shortcutPromptDialog
	title      string
	windowRect clip.Rect
	cfg        javascriptWindowConfig
	scrollerY  *widget.List
	listY      material.ListStyle
	scrollerX  *widget.List
	listX      material.ListStyle
	focused    bool
}

func (w *javascriptWindow) show() {
	w.mutex.Lock()
	if w.window == nil {
		w.window = new(app.Window)
		opts := []app.Option{
			app.Title(w.title),
			app.Size(w.cfg.size.width, w.cfg.size.height),
			app.TopMost(w.cfg.top),
			app.Decorated(w.cfg.titleBar),
		}
		if w.cfg.maxSize != nil {
			opts = append(opts, app.MaxSize(w.cfg.maxSize.width, w.cfg.maxSize.height))
		}
		if w.cfg.minSize != nil {
			opts = append(opts, app.MinSize(w.cfg.minSize.width, w.cfg.minSize.height))
		}
		w.window.Option(opts...)
		w.mutex.Unlock()
		w.dlg.window = w
		w.dlg.scheduleTimer()
		go w.run()
		return
	}
	w.mutex.Unlock()
	w.dlg.scheduleTimer()
	w.raise()
}

func (w *javascriptWindow) raise() {
	go func() {
		w.window.Perform(system.ActionRaise)
	}()
}

func (w *javascriptWindow) run() {
	defer func() {
		w.mutex.Lock()
		w.window = nil
		w.dlg.window = nil
		w.mutex.Unlock()
		javascriptWindows.closed(w)
	}()
	for {
		switch e := w.window.Event().(type) {
		case app.DestroyEvent:
			return
		case app.ConfigEvent:
			// shame we can't reliably know window mode changing :(
			w.focused = e.Config.Focused
		case app.FrameEvent:
			var ops op.Ops
			gtx := app.NewContext(&ops, e)
			w.windowRect = clip.Rect{Max: gtx.Constraints.Max}
			if w.cfg.background != nil {
				paint.FillShape(gtx.Ops, *w.cfg.background, w.windowRect.Op())
			} else {
				paint.FillShape(gtx.Ops, backgroundColor, w.windowRect.Op())
			}
			w.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (w *javascriptWindow) layout(gtx layout.Context) {
	if w.cfg.autoSize {
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max = image.Point{X: 1e6, Y: 1e6}
		useScroll := false
		if w.cfg.maxSize != nil {
			gtx.Constraints.Max.X, gtx.Constraints.Max.Y = gtx.Dp(w.cfg.maxSize.width), gtx.Dp(w.cfg.maxSize.height)
			useScroll = w.cfg.scrollVertical || w.cfg.scrollHorizontal
		}
		macro := op.Record(gtx.Ops)
		var dims layout.Dimensions
		if useScroll {
			dims = w.layoutScroll(gtx)
		} else {
			dims = w.layoutInset(gtx)
		}
		wd, ht := gtx.Metric.PxToDp(dims.Size.X), gtx.Metric.PxToDp(dims.Size.Y)
		w.window.Option(app.Size(wd, ht))
		call := macro.Stop()
		call.Add(gtx.Ops)
		return
	}
	w.layoutScroll(gtx)
}

func (w *javascriptWindow) layoutScroll(gtx layout.Context) layout.Dimensions {
	switch {
	case w.cfg.scrollVertical && w.cfg.scrollHorizontal:
		return w.listY.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return w.listX.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return w.layoutInset(gtx)
			})
		})
	case w.cfg.scrollVertical:
		return w.listY.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return w.layoutInset(gtx)
		})
	case w.cfg.scrollHorizontal:
		return w.listX.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return w.layoutInset(gtx)
		})
	default:
		return w.layoutInset(gtx)
	}
}

func (w *javascriptWindow) layoutInset(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: w.cfg.padding.top, Bottom: w.cfg.padding.bottom, Left: w.cfg.padding.left, Right: w.cfg.padding.right}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return w.dlg.layoutDialog(gtx)
	})
}

func (w *javascriptWindow) showing() bool {
	return w.window != nil
}

func (w *javascriptWindow) invalidate() {
	if w.window != nil {
		w.window.Invalidate()
	}
}

func (w *javascriptWindow) close() {
	if w.window != nil {
		w.window.Perform(system.ActionClose)
	}
}

func (w *javascriptWindow) minimize() {
	if w.window != nil {
		w.window.Perform(system.ActionMinimize)
	}
}

func (w *javascriptWindow) maximize() {
	if w.window != nil {
		w.window.Perform(system.ActionMaximize)
	}
}

func (w *javascriptWindow) unMaximize() {
	if w.window != nil {
		w.window.Perform(system.ActionUnmaximize)
	}
}

func (w *javascriptWindow) fullScreen() {
	if w.window != nil {
		w.window.Perform(system.ActionFullscreen)
	}
}

func (w *javascriptWindow) toTop(t bool) {
	if w.window != nil {
		w.window.Option(app.TopMost(t))
	}
}
