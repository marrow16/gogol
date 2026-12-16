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
	"sync"
)

func (d *shortcutPromptDialog) ShowWindow(args ...any) {
	cfg := javascriptWindowConfig{
		autoSize: false,
		top:      false,
		width:    400,
		height:   400,
	}
	if len(args) > 0 {
		if m, ok := args[0].(map[string]any); ok {
			opts := jsItemDecoder(m)
			cfg.width = max(opts.integer("width", cfg.width), 40)
			cfg.height = max(opts.integer("height", cfg.height), 50)
			cfg.top = opts.bool("top", false)
			cfg.autoSize = opts.bool("autoSize", false)
			cfg.scrollHorizontal = opts.bool("scrollHorizontal", false)
		}
	}
	go func() {
		d.js.isRunning = func() bool {
			return true
		}
		javascriptWindows.show(d, cfg)
	}()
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
		ll := widget.List{Axis: layout.Vertical}
		if cfg.scrollHorizontal {
			ll.Axis = layout.Horizontal
		}
		w = &javascriptWindow{
			dlg:        dlg,
			title:      dlg.prompt,
			layoutList: ll,
			cfg:        cfg,
		}
		jw.windows[dlg.prompt] = w
	}
	gw := w.show()
	go func() {
		gw.Perform(system.ActionRaise)
	}()
}

func (jw *jsWindowsHolder) closed(w *javascriptWindow) {
	jw.mutex.Lock()
	delete(jw.windows, w.title)
	jw.mutex.Unlock()
}

type javascriptWindowConfig struct {
	autoSize         bool
	top              bool
	width            int
	height           int
	scrollHorizontal bool
}

type javascriptWindow struct {
	mutex      sync.Mutex
	window     *app.Window
	dlg        *shortcutPromptDialog
	layoutList widget.List
	title      string
	windowRect clip.Rect
	cfg        javascriptWindowConfig
}

func (w *javascriptWindow) show() *app.Window {
	w.mutex.Lock()
	if w.window == nil {
		w.window = new(app.Window)
		w.window.Option(
			app.Title("GoGoL - "+w.title),
			app.Size(unit.Dp(w.cfg.width), unit.Dp(w.cfg.height)),
			app.TopMost(w.cfg.top),
		)
		w.mutex.Unlock()
		w.dlg.window = w.window
		w.dlg.scheduleTimer()
		go w.run()
		return w.window
	}
	existing := w.window
	w.dlg.window = w.window
	w.dlg.scheduleTimer()
	w.mutex.Unlock()
	existing.Invalidate()
	return existing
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
		case app.FrameEvent:
			var ops op.Ops
			gtx := app.NewContext(&ops, e)
			w.windowRect = clip.Rect{Max: gtx.Constraints.Max}
			paint.FillShape(gtx.Ops, backgroundColor, w.windowRect.Op())
			w.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (w *javascriptWindow) layout(gtx layout.Context) {
	if w.cfg.autoSize {
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max = image.Point{X: 1e6, Y: 1e6}
		macro := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 8, Bottom: 8, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return w.dlg.layoutDialog(gtx)
		})
		wd, ht := gtx.Metric.PxToDp(dims.Size.X), gtx.Metric.PxToDp(dims.Size.Y)
		w.window.Option(app.Size(wd, ht))
		call := macro.Stop()
		call.Add(gtx.Ops)
		return
	}
	material.List(theme, &w.layoutList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.Inset{Top: 8, Bottom: 8, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return w.dlg.layoutDialog(gtx)
		})
	})
}
