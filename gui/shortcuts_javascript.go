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
	if filename, err = resolveSavePath(c.shortcutVarString(ah)); err == nil {
		var src []byte
		if src, err = os.ReadFile(filename); err == nil {
			rt := c.createJavascriptRuntime(ah, filepath.Dir(filename), callStack)
			requireLoader := func(path string) ([]byte, error) {
				if !filepath.IsAbs(path) {
					path = filepath.Join(filepath.Dir(filename), path)
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return nil, require.ModuleFileDoesNotExistError
				}
				return data, nil
			}
			registry := require.NewRegistry(require.WithLoader(requireLoader))
			registry.Enable(rt)
			err = runJavascript(rt, string(src))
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

func (c *Core) createJavascriptRuntime(ah shortcuts.ActionHolder, basePath string, callStack []string) *goja.Runtime {
	rt := goja.New()
	_ = rt.Set("exceptions", false)
	c.registerJavascriptFunctions(rt, ah, basePath, callStack)
	return rt
}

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
