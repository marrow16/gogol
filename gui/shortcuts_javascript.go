package gui

import (
	"errors"
	"fmt"
	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/marrow16/gogol/gui/shortcuts"
	"os"
	"path/filepath"
)

func (c *Core) shortcutJavascript(ah shortcuts.ActionHolder, callStack []string) {
	var err error
	var filename string
	c.shortcutPrompt = nil
	c.shortcutPromptMenu = nil
	c.shortcutPromptDialog = nil
	if filename, err = resolvePath(c.shortcutVarString(ah)); err == nil {
		var src []byte
		if src, err = os.ReadFile(filename); err == nil {
			js := c.createJavascriptRuntime(ah, filepath.Dir(filename), callStack)
			err = js.run(string(src))
			c.shortcutPrompt = nil
			c.shortcutPromptMenu = nil
			c.shortcutPromptDialog = nil
		}
	}
	if err != nil {
		if _, ok := errors.AsType[*goja.InterruptedError](err); !ok {
			if ge, ok := errors.AsType[*goja.Exception](err); ok {
				if ge.Value() != nil {
					err = fmt.Errorf("uncaught exception: %s", ge.Value().ToString().String())
				}
			}
			c.shortcutErrorLogger.Error(err, &ah)
		} else {
			c.shortcutErrorLogger.Warn("javascript interrupted", &ah)
		}
	}
}

func runJavascript(rt *goja.Runtime, src string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	_, err = rt.RunString(src)
	return err
}

type javascript struct {
	core      *Core
	rt        *goja.Runtime
	isRunning func() bool
	basePath  jsPath
	ah        shortcuts.ActionHolder
	jsi       *jsImages
	jsh       *jsHttp
	callStack []string
}

func (js *javascript) requireLoader(path string) (data []byte, err error) {
	if path, err = js.basePath.resolve(path, false); err == nil {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		err = require.ModuleFileDoesNotExistError
	}
	return data, err
}

func (js *javascript) run(src string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	_, err = js.rt.RunString(src)
	return err
}

func (js *javascript) logError(err error, fname string) {
	js.core.shortcutErrorLogger.Error(err, &js.ah, jsCallInfo(js.rt, fname)...)
	if js.rt.Get("exceptions").ToBoolean() {
		panic(js.rt.ToValue(err.Error()))
	}
}

func (c *Core) createJavascriptRuntime(ah shortcuts.ActionHolder, basePath string, callStack []string) *javascript {
	rt := goja.New()
	result := &javascript{
		core:      c,
		rt:        rt,
		isRunning: c.isShortcutsRunning,
		basePath:  jsPath(basePath),
		ah:        ah,
		callStack: callStack,
	}
	registry := require.NewRegistry(require.WithLoader(result.requireLoader))
	registry.Enable(rt)
	result.registerFunctions()
	return result
}

/*
func (c *Core) createJavascriptRuntimeWAS(ah shortcuts.ActionHolder, basePath string, callStack []string) *goja.Runtime {
	rt := goja.New()
	_ = rt.Set("exceptions", false)
	c.registerJavascriptFunctions(rt, ah, basePath, callStack)
	return rt
}
*/

func (c *Core) javascriptPromptsActive() bool {
	return c.shortcutPrompt != nil || c.shortcutPromptMenu != nil || c.shortcutPromptDialog != nil
}

func jsCallInfo(rt *goja.Runtime, fn string) []any {
	stack := rt.CaptureCallStack(2, nil)
	if len(stack) > 1 {
		caller := stack[1]
		pos := caller.Position()
		return []any{"function", fn, "line", pos.Line, "column", pos.Column}
	}
	return nil
}
