package gui

import (
	"errors"
	"fmt"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/dop251/goja"
	"github.com/marrow16/gogol/gui/controls"
	"io"
	"maps"
	"strings"
	"sync"
	"time"
)

func newShortcutPromptDialog(js *javascript, prompt string, def []any) (*shortcutPromptDialog, error) {
	if len(prompt) == 0 {
		prompt = "Prompt"
	}
	result := &shortcutPromptDialog{
		js:        js,
		reply:     make(chan map[string]any),
		prompt:    prompt,
		items:     make([]dialogItem, 0, len(def)),
		labels:    make([]string, 0, len(def)),
		setValues: make(map[string]any),
		hidden:    make(map[string]bool),
	}
	okLabel := "Ok"
	cancelLabel := "Cancel"
	ctrls := 0
	var initFunc func(goja.FunctionCall) goja.Value
	for _, i := range def {
		switch it := i.(type) {
		case string:
			result.items = append(result.items, dialogItemHeader(it))
		case map[string]any:
			itm := jsItemDecoder(it)
			if typeStr, ok := itm.isString("type"); ok {
				lbl := ""
				if s, ok := itm.isString("label"); ok {
					lbl = s
				}
				switch strings.ToLower(typeStr) {
				case "ok":
					if lbl != "" {
						okLabel = lbl
					}
					result.onOkClick, _ = itm.jsFunc("onClick")
				case "cancel":
					if lbl != "" {
						cancelLabel = lbl
					}
					result.onCancelClick, _ = itm.jsFunc("onClick")
				case "init", "initialise", "initialize":
					for k, v := range itm {
						if k != "type" {
							switch k {
							case "func":
								initFunc, _ = itm.jsFunc("func")
							case "onChange":
								result.onChangeCallback, _ = itm.jsFunc("onChange")
							case "hide":
								switch vt := v.(type) {
								case string:
									result.hidden[vt] = true
								case []any:
									for _, name := range vt {
										result.hidden[fmt.Sprintf("%v", name)] = true
									}
								}
							case "focused":
								if s, ok := v.(string); ok {
									result.setFocused = s
								}
							default:
								result.setValues[k] = v
							}
						}
					}
				default:
					if item, addLabel := buildPromptDialogItem(result, typeStr, lbl, it); item != nil {
						ctrls++
						result.items = append(result.items, item)
						if addLabel {
							result.labels = append(result.labels, lbl)
						}
					}
				}
			}
		}
	}
	if ctrls == 0 {
		return nil, errors.New("no valid control in dialog")
	}
	result.btnOk = controls.NewButton(theme, okLabel)
	result.btnCancel = controls.NewButton(theme, cancelLabel)
	result.wrapper = js.rt.ToValue(result)
	if initFunc != nil {
		response := make(map[string]any)
		maps.Copy(response, result.setValues)
		for _, item := range result.items {
			item.response(response)
		}
		result.jsCall(initFunc, response)
	}
	return result, nil
}

type shortcutPromptDialog struct {
	js               *javascript
	wrapper          goja.Value
	onChangeCallback func(goja.FunctionCall) goja.Value
	reply            chan map[string]any
	showing          bool
	prompt           string
	btnOk            *controls.Button
	onOkClick        func(goja.FunctionCall) goja.Value
	btnCancel        *controls.Button
	onCancelClick    func(goja.FunctionCall) goja.Value
	items            []dialogItem
	labels           []string
	hidden           map[string]bool
	setValues        map[string]any
	setFocused       string
	onTimerCallback  func(goja.FunctionCall) goja.Value
	onTimerDuration  time.Duration
	onTimer          *time.Timer
	copyBuffer       string
	mutex            sync.RWMutex
	window           *javascriptWindow
}

func (d *shortcutPromptDialog) copySetValues() map[string]any {
	d.mutex.RLock()
	result := make(map[string]any, len(d.setValues))
	maps.Copy(result, d.setValues)
	d.mutex.RUnlock()
	return result
}

func (d *shortcutPromptDialog) wait() map[string]any {
	d.showing = true
	d.scheduleTimer()
	for {
		select {
		case reply, ok := <-d.reply:
			d.showing = false
			d.js.core.shortcutPromptDialog = nil
			if ok {
				return reply
			}
			return nil
		}
	}
}

func (d *shortcutPromptDialog) timerEnabled() bool {
	return d.onTimerCallback != nil && (d.inWindowRunning() || (d.js.core.shortcutPromptDialog == d && d.showing))
}

func (d *shortcutPromptDialog) scheduleTimer() {
	if d.timerEnabled() {
		d.onTimer = time.AfterFunc(d.onTimerDuration, func() {
			d.jsCall(d.onTimerCallback, map[string]any{})
			d.scheduleTimer()
		})
	}
}

func (d *shortcutPromptDialog) escape() {
	d.reply <- nil
}

func (d *shortcutPromptDialog) layout(gtx layout.Context) layout.Dimensions {
	if d.setFocused != "" {
		for _, item := range d.items {
			if ok := item.setFocused(gtx, d.setFocused); ok {
				break
			}
		}
		d.setFocused = ""
	}
	macro := op.Record(gtx.Ops)
	dims := inset(8, 8, 8, 8, d.layoutDialog)(gtx)
	call := macro.Stop()
	paint.FillShape(gtx.Ops, backgroundColor, clip.Rect{Max: dims.Size}.Op())
	borders(gtx, dims, borderColor, true, true, false, true)
	call.Add(gtx.Ops)
	return dims
}

func (d *shortcutPromptDialog) invalidate() {
	if d.window != nil {
		d.window.invalidate()
	} else {
		window.Invalidate()
	}
}

func (d *shortcutPromptDialog) changed(name string, value any) {
	if d.onChangeCallback != nil && name != "" {
		d.jsCall(d.onChangeCallback, map[string]any{"value": value, "name": name})
		d.invalidate()
	}
}

func (d *shortcutPromptDialog) jsCall(fn func(goja.FunctionCall) goja.Value, response map[string]any) bool {
	defer func() {
		if r := recover(); r != nil {
			// suppress go runtime panics...
			// goja is not goroutine safe and running in windows can cause spurious panics :(
			if !strings.HasPrefix(fmt.Sprintf("%T", r), "runtime.") {
				switch tr := r.(type) {
				case *goja.Exception:
					d.js.core.shortcutErrorLogger.Error(tr, d.js.callStack, &d.js.ah)
				default:
					d.js.core.shortcutErrorLogger.Error(fmt.Errorf("call js: %v", r), d.js.callStack, &d.js.ah)
				}
			}
		}
	}()
	val := fn(goja.FunctionCall{This: goja.Undefined(), Arguments: []goja.Value{d.js.rt.ToValue(response), d.wrapper}})
	return val.ToBoolean()
}

func (d *shortcutPromptDialog) submit(response map[string]any, button string) {
	if button != "" {
		response["button"] = button
	}
	d.mutex.RLock()
	maps.Copy(response, d.setValues)
	d.mutex.RUnlock()
	d.reply <- response
}

func (d *shortcutPromptDialog) layoutDialog(gtx layout.Context) layout.Dimensions {
	if len(d.copyBuffer) > 0 {
		gtx.Execute(clipboard.WriteCmd{
			Type: clipboardWriteType,
			Data: io.NopCloser(strings.NewReader(d.copyBuffer)),
		})
		d.copyBuffer = ""
	}
	labelWidth := measureMaxText(gtx, font.Bold, d.labels...)
	response := d.copySetValues()
	for _, item := range d.items {
		item.response(response)
	}
	if d.btnOk.Clicked(gtx) {
		ok := true
		if d.onOkClick != nil {
			ok = !d.jsCall(d.onOkClick, response)
		}
		if ok {
			d.submit(response, "OK")
		}
	}
	if d.btnCancel.Clicked(gtx) {
		if d.onCancelClick != nil {
			d.jsCall(d.onCancelClick, response)
		}
		d.reply <- nil
	}
	rows := make([]layout.FlexChild, 0, len(d.items)+1)
	txtDims := measureText(gtx, "\u2003").Size
	htDims := measureText(gtx, "Yy").Size
	txtDims.Y = htDims.Y
	for _, i := range d.items {
		item := i
		if item.when(response, d) && !d.isHidden(item) {
			rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
				return item.layout(gtx, d, response, txtDims, labelWidth)
			}))
		}
	}
	hideOk, hideCancel := d.isButtonsHidden()
	switch {
	case !hideOk && !hideCancel:
		rows = append(rows, rigid(inset(8, 0, 0, 0, flexHorizontal(10, rigid(d.btnOk.Layout), rigid(d.btnCancel.Layout)))))
	case !hideOk:
		rows = append(rows, rigid(inset(8, 0, 0, 0, flexHorizontal(0, rigid(d.btnOk.Layout)))))
	case !hideCancel:
		rows = append(rows, rigid(inset(8, 0, 0, 0, flexHorizontal(0, rigid(d.btnCancel.Layout)))))
	}
	return flexVertical(10, rows...)(gtx)
}

func (d *shortcutPromptDialog) isButtonsHidden() (hideOk, hideCancel bool) {
	if d.inWindow() {
		hideOk, hideCancel = true, true
	} else {
		d.mutex.RLock()
		hideOk, hideCancel = d.hidden["ok"], d.hidden["cancel"]
		d.mutex.RUnlock()
	}
	return hideOk, hideCancel
}

func (d *shortcutPromptDialog) isHidden(item dialogItem) bool {
	name, ok := item.getName()
	if !ok {
		return false
	}
	d.mutex.RLock()
	result := d.hidden[name]
	d.mutex.RUnlock()
	return result
}

func (d *shortcutPromptDialog) Invalidate() {
	d.invalidate()
}

func (d *shortcutPromptDialog) Show(names ...string) {
	d.mutex.Lock()
	for _, name := range names {
		delete(d.hidden, name)
	}
	d.mutex.Unlock()
	d.invalidate()
}

func (d *shortcutPromptDialog) Hide(names ...string) {
	d.mutex.Lock()
	for _, name := range names {
		d.hidden[name] = true
	}
	d.mutex.Unlock()
	d.invalidate()
}

func (d *shortcutPromptDialog) IsHidden(name string) bool {
	d.mutex.RLock()
	result := d.hidden[name]
	d.mutex.RUnlock()
	return result
}

func (d *shortcutPromptDialog) Control(name string) any {
	for _, i := range d.items {
		if v, ok := i.getControl(name); ok {
			return v
		}
	}
	return nil
}

func (d *shortcutPromptDialog) Get(name string) any {
	var result any
	got := false
	for _, i := range d.items {
		if v, ok := i.get(name); ok {
			got = true
			result = v
			break
		}
	}
	if !got {
		d.mutex.RLock()
		result = d.setValues[name]
		d.mutex.RUnlock()
	}
	return result
}

func (d *shortcutPromptDialog) Set(name string, value any) {
	set := false
	switch name {
	case "ok":
		switch vt := value.(type) {
		case nil:
			d.btnOk.Label("Ok")
		case string:
			d.btnOk.Label(vt)
		default:
			d.btnOk.Label(fmt.Sprintf("%v", value))
		}
		set = true
	case "cancel":
		switch vt := value.(type) {
		case nil:
			d.btnCancel.Label("Cancel")
		case string:
			d.btnCancel.Label(vt)
		default:
			d.btnCancel.Label(fmt.Sprintf("%v", value))
		}
		set = true
	default:
		for _, i := range d.items {
			set = set || i.set(name, value)
		}
	}
	if !set {
		d.mutex.Lock()
		// not a known control - just set as named value
		if value == nil {
			delete(d.setValues, name)
		} else {
			d.setValues[name] = value
		}
		d.mutex.Unlock()
	}
	d.invalidate()
}

func (d *shortcutPromptDialog) Clear(name string) {
	d.mutex.Lock()
	delete(d.setValues, name)
	d.mutex.Unlock()
	for _, i := range d.items {
		i.set(name, nil)
	}
	d.invalidate()
}

func (d *shortcutPromptDialog) SetFocused(name string) {
	d.mutex.Lock()
	d.setFocused = name
	d.mutex.Unlock()
	d.invalidate()
}

func (d *shortcutPromptDialog) SetClipboard(value string) {
	d.mutex.Lock()
	d.copyBuffer = value
	d.mutex.Unlock()
	d.invalidate()
}

func (d *shortcutPromptDialog) Ok() {
	if !d.inWindow() {
		response := d.copySetValues()
		for _, item := range d.items {
			item.response(response)
		}
		d.submit(response, "")
	}
}

func (d *shortcutPromptDialog) Cancel() {
	if !d.inWindow() {
		if d.onCancelClick != nil {
			response := d.copySetValues()
			for _, item := range d.items {
				item.response(response)
			}
			d.jsCall(d.onCancelClick, response)
		}
		d.reply <- nil
	}
}

func (d *shortcutPromptDialog) OnChange(args ...any) any {
	if len(args) > 0 {
		switch vt := args[0].(type) {
		case nil:
			d.onChangeCallback = nil
		case func(goja.FunctionCall) goja.Value:
			d.onChangeCallback = vt
		}
	}
	return d.wrapper
}

func (d *shortcutPromptDialog) OnTimer(args ...any) any {
	if len(args) > 0 {
		d.mutex.Lock()
		ok := false
		switch vt := args[0].(type) {
		case int:
			if vt > 0 {
				d.onTimerDuration = time.Duration(vt) * time.Millisecond
				ok = true
			}
		case int64:
			if vt > 0 {
				d.onTimerDuration = time.Duration(vt) * time.Millisecond
				ok = true
			}
		}
		if ok {
			d.onTimerCallback, ok = args[1].(func(goja.FunctionCall) goja.Value)
		}
		if !ok && d.onTimer != nil {
			d.onTimer.Stop()
			d.onTimer = nil
		}
		d.mutex.Unlock()
		if ok {
			d.scheduleTimer()
		}
	}
	return d.wrapper
}

func (d *shortcutPromptDialog) inWindow() bool {
	return d.window != nil
}

func (d *shortcutPromptDialog) inWindowRunning() bool {
	return d.window != nil && d.window.showing()
}

func (d *shortcutPromptDialog) Activate() any {
	if d.inWindow() {
		return nil
	}
	if !d.js.core.javascriptPromptsActive() {
		if !d.js.core.isShortcutsRunning() {
			d.js.rt.Interrupt(nil)
			return nil
		}
		d.js.core.shortcutPromptDialog = d
		d.invalidate()
		reply := d.wait()
		return reply
	} else {
		d.js.core.shortcutErrorLogger.Error(errors.New("prompt already active"), d.js.callStack, &d.js.ah, jsCallInfo(d.js.rt, ".Activate()")...)
	}
	return nil
}

func (d *shortcutPromptDialog) InWindow() bool {
	return d.inWindow()
}

func (d *shortcutPromptDialog) Raise() {
	if d.inWindow() {
		d.window.raise()
	}
}

func (d *shortcutPromptDialog) Top(args ...any) {
	if d.inWindow() {
		top := true
		if len(args) > 0 {
			if v, ok := args[0].(bool); ok {
				top = v
			}
		}
		d.window.toTop(top)
	}
}

func (d *shortcutPromptDialog) Close() {
	if d.inWindow() {
		d.window.close()
	} else {
		d.escape()
	}
}

func (d *shortcutPromptDialog) WindowFocused() bool {
	if d.inWindow() {
		return d.window.focused
	}
	return false
}

func (d *shortcutPromptDialog) Minimize() {
	if d.inWindow() {
		d.window.minimize()
	}
}

func (d *shortcutPromptDialog) Maximize() {
	if d.inWindow() {
		d.window.maximize()
	}
}

func (d *shortcutPromptDialog) UnMaximize() {
	if d.inWindow() {
		d.window.unMaximize()
	}
}

func (d *shortcutPromptDialog) FullScreen() {
	if d.inWindow() {
		d.window.fullScreen()
	}
}
