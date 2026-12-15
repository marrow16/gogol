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
	"sync"
)

func (d *shortcutPromptDialog) ShowWindow(args ...any) {
	w, h := 400, 400
	if len(args) > 0 {
		if m, ok := args[0].(map[string]any); ok {
			opts := jsItemDecoder(m)
			w = max(opts.integer("width", w), 100)
			h = max(opts.integer("height", h), 50)
		}
	}
	go func() {
		d.js.isRunning = func() bool {
			return true
		}
		javascriptWindows.show(d, w, h)
	}()
}

type jsWindowsHolder struct {
	mutex   sync.Mutex
	windows map[string]*javascriptWindow
}

var javascriptWindows = &jsWindowsHolder{
	windows: make(map[string]*javascriptWindow),
}

func (jw *jsWindowsHolder) show(dlg *shortcutPromptDialog, width, height int) {
	jw.mutex.Lock()
	defer jw.mutex.Unlock()
	dlg.mutex.Lock()
	dlg.hidden["ok"] = true
	dlg.hidden["cancel"] = true
	dlg.mutex.Unlock()
	w, exists := jw.windows[dlg.prompt]
	if !exists {
		w = &javascriptWindow{
			dlg:           dlg,
			title:         dlg.prompt,
			layoutList:    widget.List{Axis: layout.Vertical},
			initialHeight: height,
			initialWidth:  width,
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

type javascriptWindow struct {
	mutex         sync.Mutex
	window        *app.Window
	dlg           *shortcutPromptDialog
	layoutList    widget.List
	title         string
	windowRect    clip.Rect
	initialWidth  int
	initialHeight int
}

func (w *javascriptWindow) show() *app.Window {
	w.mutex.Lock()
	if w.window == nil {
		w.window = new(app.Window)
		w.window.Option(
			app.Title("GoGoL - "+w.title),
			app.Size(unit.Dp(w.initialWidth), unit.Dp(w.initialHeight)),
		)
		w.mutex.Unlock()
		w.dlg.window = w.window
		go w.run()
		return w.window
	}
	existing := w.window
	w.dlg.window = w.window
	w.mutex.Unlock()
	existing.Invalidate()
	return existing
}

func (w *javascriptWindow) run() {
	defer func() {
		w.mutex.Lock()
		w.window = nil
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
			w.initialWidth = int(float32(w.windowRect.Max.X) / gtx.Metric.PxPerDp)
			w.initialHeight = int(float32(w.windowRect.Max.Y) / gtx.Metric.PxPerDp)
			paint.FillShape(gtx.Ops, backgroundColor, w.windowRect.Op())
			w.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (w *javascriptWindow) layout(gtx layout.Context) {
	material.List(theme, &w.layoutList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.Inset{Top: 8, Bottom: 8, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return w.dlg.layoutDialog(gtx)
		})
	})
}
