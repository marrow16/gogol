package gui

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dop251/goja"
	"github.com/marrow16/gogol/animator"
	"github.com/marrow16/gogol/imaging"
	"github.com/marrow16/gogol/logic"
	"github.com/marrow16/gogol/logic/meta"
	"github.com/marrow16/gogol/patterns"
	"github.com/marrow16/gogol/recipes"
	"golang.org/x/image/colornames"
	"image"
	"image/color"
	"io"
	"io/fs"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (js *javascript) registerFunctions() {
	_ = js.rt.Set("callStack", slices.Clone(js.callStack))
	js.jsi = &jsImages{js: js}
	_ = js.rt.Set("images", js.jsi)
	js.jsh = &jsHttp{
		js:              js,
		client:          &http.Client{Timeout: 10 * time.Second},
		maxResponseSize: 10 * 1024 * 1024,
	}
	_ = js.rt.Set("http", js.jsh)
	objs := make(map[string]*goja.Object)
	for name, fn := range jsFunctions {
		if objName, mName, ok := strings.Cut(name, "."); ok {
			obj, ok := objs[objName]
			if !ok {
				obj = js.rt.NewObject()
				objs[objName] = obj
			}
			_ = obj.Set(mName, js.wrapFunction(name, fn))
		} else {
			_ = js.rt.Set(name, js.wrapFunction(name, fn))
		}
		if cName, ok := jsConstructorAlts[name]; ok {
			_ = js.rt.Set(cName, func(call goja.ConstructorCall) *goja.Object {
				if !js.isRunning() {
					js.rt.Interrupt(nil)
					return nil
				}
				v, err := fn(js, call.Arguments, true)
				if err != nil {
					js.core.shortcutErrorLogger.Error(err, &js.ah, jsCallInfo(js.rt, name)...)
					if js.rt.Get("exceptions").ToBoolean() {
						panic(js.rt.ToValue(err.Error()))
					}
				}
				if v != nil {
					return js.rt.ToValue(v).ToObject(js.rt)
				}
				return nil
			})
		}
	}
	for name, fn := range jsConstructors {
		_ = js.rt.Set(name, func(call goja.ConstructorCall) *goja.Object {
			if !js.isRunning() {
				js.rt.Interrupt(nil)
				return nil
			}
			v, err := fn(js, call.Arguments)
			if err != nil {
				js.core.shortcutErrorLogger.Error(err, &js.ah, jsCallInfo(js.rt, name)...)
				if js.rt.Get("exceptions").ToBoolean() {
					panic(js.rt.ToValue(err.Error()))
				}
			}
			if v != nil {
				return js.rt.ToValue(v).ToObject(js.rt)
			}
			return nil
		})
	}
	for k, v := range objs {
		_ = js.rt.Set(k, v)
	}

}

func (js *javascript) wrapFunction(name string, fn func(*javascript, []goja.Value, bool) (any, error)) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		if !js.isRunning() {
			js.rt.Interrupt(nil)
			return nil
		}
		v, err := fn(js, call.Arguments, false)
		if err != nil {
			js.core.shortcutErrorLogger.Error(err, &js.ah, jsCallInfo(js.rt, name)...)
			if js.rt.Get("exceptions").ToBoolean() {
				panic(js.rt.ToValue(err.Error()))
			}
		}
		if v != nil {
			return js.rt.ToValue(v)
		}
		return goja.Undefined()
	}
}

/*
func (c *Core) registerJavascriptFunctions(rt *goja.Runtime, ah shortcuts.ActionHolder, basePath string, callStack []string) {
	_ = rt.Set("callStack", slices.Clone(callStack))
	registerJavascriptImages(c, rt, ah, basePath)
	registerJavascriptHttp(c, rt, ah)
	objs := make(map[string]*goja.Object)
	for name, fn := range jsFunctions {
		if objName, mName, ok := strings.Cut(name, "."); ok {
			obj, ok := objs[objName]
			if !ok {
				obj = rt.NewObject()
				objs[objName] = obj
			}
			_ = obj.Set(mName, c.wrapJavascriptFunc(name, fn, rt, ah, basePath))
		} else {
			_ = rt.Set(name, c.wrapJavascriptFunc(name, fn, rt, ah, basePath))
		}
		if cName, ok := jsConstructors[name]; ok {
			_ = rt.Set(cName, func(call goja.ConstructorCall) *goja.Object {
				if !c.isShortcutsRunning() {
					rt.Interrupt(nil)
					return nil
				}
				v, err := fn(c, rt, call.Arguments, jsPath(basePath), true)
				if err != nil {
					c.shortcutErrorLogger.Error(err, &ah, jsCallInfo(rt, name)...)
					if rt.Get("exceptions").ToBoolean() {
						panic(rt.ToValue(err.Error()))
					}
				}
				if v != nil {
					return rt.ToValue(v).ToObject(rt)
				}
				return nil
			})
		}
	}
	for k, v := range objs {
		_ = rt.Set(k, v)
	}
}

func (c *Core) wrapJavascriptFunc(name string, fn func(*Core, *goja.Runtime, []goja.Value, jsPath, bool) (any, error), rt *goja.Runtime, ah shortcuts.ActionHolder, basePath string) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		if !c.isShortcutsRunning() {
			rt.Interrupt(nil)
			return nil
		}
		v, err := fn(c, rt, call.Arguments, jsPath(basePath), false)
		if err != nil {
			c.shortcutErrorLogger.Error(err, &ah, jsCallInfo(rt, name)...)
			if rt.Get("exceptions").ToBoolean() {
				panic(rt.ToValue(err.Error()))
			}
		}
		if v != nil {
			return rt.ToValue(v)
		}
		return goja.Undefined()
	}
}
*/

type jsPath string

func (p jsPath) resolve(path string, mkdirs bool) (string, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(string(p), path)
	}
	if mkdirs {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("invalid path: %w", err)
		}
	}
	return path, nil
}

var jsFunctions = map[string]func(*javascript, []goja.Value, bool) (any, error){
	"borders": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			val := args[0].ToBoolean()
			js.core.setCellBorders(val)
		}
		return js.core.settings.CellBorders, nil
	},
	"boundaryMode": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToString().String()
			if bm := logic.BoundaryModeFromString(val, -1); bm != -1 {
				js.core.setBoundaryMode(bm)
			} else {
				err = errors.New("invalid/unkown boundary mode")
			}
		}
		return js.core.gridHolder.grid.BoundaryMode().String(), err
	},
	"cellAliveColor": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToString().String()
			if clr, ok := parseColor(val); ok {
				js.core.stop()
				js.core.settings.CellAliveColor = clr
				js.core.gridHolder.grid.Draw()
			} else {
				err = fmt.Errorf("invalid color %q", val)
			}
		}
		clr := js.core.settings.CellAliveColor
		return fmt.Sprintf("#%02X%02X%02X", clr.R, clr.G, clr.B), err
	},
	"cellDeadColor": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToString().String()
			if clr, ok := parseColor(val); ok {
				js.core.stop()
				js.core.settings.CellDeadColor = clr
				js.core.gridHolder.grid.Draw()
			} else {
				err = fmt.Errorf("invalid color %q", val)
			}
		}
		clr := js.core.settings.CellDeadColor
		return fmt.Sprintf("#%02X%02X%02X", clr.R, clr.G, clr.B), err
	},
	"cellBorderColor": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToString().String()
			if clr, ok := parseColor(val); ok {
				js.core.stop()
				js.core.settings.CellBorderColor = clr
				js.core.gridHolder.grid.Draw()
			} else {
				err = fmt.Errorf("invalid color %q", val)
			}
		}
		clr := js.core.settings.CellBorderColor
		return fmt.Sprintf("#%02X%02X%02X", clr.R, clr.G, clr.B), err
	},
	"cellSize": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 1 && val <= 100 {
				js.core.setCellSize(int(val))
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 1, 100)
			}
		}
		return js.core.settings.CellSize, err
	},
	"gridWidth": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 3 && val <= 99999 {
				js.core.gridResize(js.core.settings.Height, int(val))
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 3, 99999)
			}
		}
		return js.core.settings.Width, err
	},
	"gridHeight": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 3 && val <= 99999 {
				js.core.gridResize(int(val), js.core.settings.Width)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 3, 99999)
			}
		}
		return js.core.settings.Height, err
	},
	"gridSize": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 1 {
			w := args[0].ToInteger()
			h := args[1].ToInteger()
			if w >= 3 && w <= 99999 {
				if h >= 3 && h <= 99999 {
					js.core.gridResize(int(h), int(w))
				} else {
					err = fmt.Errorf("height %d is out of range (%d-%d)", h, 3, 99999)
				}
			} else {
				err = fmt.Errorf("width %d is out of range (%d-%d)", w, 3, 99999)
			}
		}
		return strconv.Itoa(js.core.settings.Width) + "X" + strconv.Itoa(js.core.settings.Height), err
	},
	"randomization": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				js.core.settings.Randomization = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		return js.core.settings.Randomization, err
	},
	"stepAheadSize": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val > 0 {
				js.core.settings.StepAheadBy = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (min %d)", val, 1)
			}
		}
		return js.core.settings.StepAheadBy, err
	},
	"stepBackSize": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val > 0 {
				js.core.settings.SkipBackBy = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (min %d)", val, 1)
			}
		}
		return js.core.settings.SkipBackBy, err
	},
	"stepDelay": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 2000 {
				js.core.settings.StepDelay = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 2000)
			}
		}
		return js.core.settings.StepDelay, err
	},
	"wrapMode": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToString().String()
			if wm := logic.WrapModeFromString(val, -1); wm != -1 {
				js.core.setWrapMode(wm)
			} else {
				err = errors.New("invalid/unkown wrap mode")
			}
		}
		return js.core.gridHolder.grid.WrapMode().String(), err
	},
	"zoom": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 10 && val <= 1000 {
				js.core.zoom(int(val))
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 10, 1000)
			}
		}
		zf := int(js.core.gridHolder.zoom * 100.0)
		return zf, err
	},
	"rule": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			arg := args[0].Export()
			switch v := arg.(type) {
			case string:
				if rule, ok := logic.Rules[v]; ok {
					js.core.setRule(rule)
				} else if rule, err = logic.NewRuleRle("", v); err == nil {
					js.core.setRule(rule)
				}
			case int64:
				var rule logic.Rule
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					js.core.setRule(rule)
				}
			case *logic.Rule:
				js.core.setRule(*v)
			case logic.Rule:
				js.core.setRule(v)
			default:
				err = errors.New("invalid arg type for rule (expected string, integer or Rule)")
			}
		}
		return js.core.gridHolder.grid.Rule(), err
	},
	"newRule": func(js *javascript, args []goja.Value, _ bool) (result any, err error) {
		var rule logic.Rule
		if len(args) > 0 {
			arg := args[0].Export()
			switch v := arg.(type) {
			case string:
				if r, ok := logic.Rules[v]; ok {
					result = r
				} else if rule, err = logic.NewRuleRle("", v); err == nil {
					result = rule
				}
			case int64:
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					result = rule
				}
			}
		}
		return result, err
	},
	"rules": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		result := make([]logic.Rule, 0, len(logic.Rules))
		for _, rule := range logic.Rules {
			result = append(result, rule)
		}
		slices.SortFunc(result, func(a, b logic.Rule) int {
			return a.Permutation() - b.Permutation()
		})
		return result, nil
	},
	"rulesCommonality": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		rules := make([]logic.Rule, 0, len(args))
		for _, arg := range args {
			val := arg.Export()
			switch v := val.(type) {
			case nil:
			case string:
				if rule, ok := logic.Rules[v]; ok {
					rules = append(rules, rule)
				} else if rule, err = logic.NewRuleRle("", v); err == nil {
					rules = append(rules, rule)
				}
			case int64:
				var rule logic.Rule
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					rules = append(rules, rule)
				}
			case int:
				var rule logic.Rule
				if rule, err = logic.NewRuleFromPermutation(v); err == nil {
					rules = append(rules, rule)
				}
			case *logic.Rule:
				rules = append(rules, *v)
			case logic.Rule:
				rules = append(rules, v)
			default:
				err = errors.New("invalid arg type for rulesCommonality (expected string, integer or Rule)")
			}
			if err != nil {
				return nil, err
			}
		}
		return meta.CommonalityFromRules(rules...)
	},
	"nameRule": func(js *javascript, args []goja.Value, _ bool) (result any, err error) {
		if len(args) > 1 {
			name := args[0].ToString().String()
			arg := args[1].Export()
			var rule logic.Rule
			switch v := arg.(type) {
			case string:
				if rule, err = logic.NewRuleRle(name, v); err == nil {
					result = rule
					js.core.settings.Rules[name] = rule.Rle()
					logic.Rules[name] = rule
				}
			case int64:
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					rule, _ = logic.NewRuleRle(name, rule.Rle())
					result = rule
					js.core.settings.Rules[name] = rule.Rle()
					logic.Rules[name] = rule
				}
			case *logic.Rule:
				rule, _ = logic.NewRuleRle(name, v.Rle())
				result = rule
				js.core.settings.Rules[name] = rule.Rle()
				logic.Rules[name] = rule
			case logic.Rule:
				rule, _ = logic.NewRuleRle(name, v.Rle())
				result = rule
				js.core.settings.Rules[name] = rule.Rle()
				logic.Rules[name] = rule
			}
		}
		return result, err
	},
	"record": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			js.core.setInstrumentationRecord(args[0].ToBoolean())
		}
		return js.core.instrumentRecord != nil, nil
	},
	"recordInstrument": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if js.core.instrumentRecord != nil {
			return &RecordInstrumentWrapper{core: js.core}, nil
		}
		return nil, nil
	},
	"statistics": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			js.core.setInstrumentationStatistics(args[0].ToBoolean())
		}
		return js.core.instrumentStatistics != nil, nil
	},
	"statisticsInstrument": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		if js.core.instrumentStatistics != nil {
			return &StatisticsInstrumentWrapper{core: js.core}, nil
		}
		return nil, nil
	},
	"animationFormat": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			val := args[0].ToString().String()
			if strings.ToLower(val) == "mp4" && animator.Mp4Available() {
				js.core.settings.AnimationFormat = "mp4"
			} else {
				js.core.settings.AnimationFormat = "gif"
			}
		}
		return js.core.settings.AnimationFormat, nil
	},
	"animationSave": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		js.core.stop()
		recorder := js.core.instrumentRecord
		skipStart := 0
		maxFrames := 0
		var metadata map[string]string
		if recorder != nil && recorder.FramesCount() > 1 {
			var filename string
			cellSize := js.core.settings.CellSize
			cellAliveColor := js.core.settings.CellAliveColor
			cellDeadColor := js.core.settings.CellDeadColor
			cellBorderColor := js.core.settings.CellBorderColor
			cellBorders := js.core.settings.CellBorders
			animationFormat := js.core.settings.AnimationFormat
			if len(args) > 0 {
				filename, err = js.basePath.resolve(args[0].ToString().String(), true)
				if len(args) > 1 {
					skipStart = int(args[1].ToInteger())
					if len(args) > 2 {
						maxFrames = int(args[2].ToInteger())
						if len(args) > 3 {
							metadata = make(map[string]string)
							rv := args[3].Export()
							if mv, ok := rv.(map[string]any); ok {
								for k, v := range mv {
									metadata[k] = fmt.Sprintf("%v", v)
								}
							}
							if len(args) > 4 {
								rv := args[4].Export()
								if mv, ok := rv.(map[string]any); ok {
									item := jsItemDecoder(mv)
									if n := item.integer("cellSize", -1); n > 0 {
										cellSize = n
									}
									if clr := item.color("aliveColor"); clr != nil {
										cellAliveColor = *clr
									}
									if clr := item.color("deadColor"); clr != nil {
										cellDeadColor = *clr
									}
									if clr := item.color("borderColor"); clr != nil {
										cellBorderColor = *clr
									}
									cellBorders = item.bool("borders", cellBorders)
									if f, ok := item.isString("format"); ok && (f == "gif" || f == "mp4") {
										animationFormat = f
									}
								}
							}
						}
					}
				}
			} else if js.core.settings.AnimationFormat != "mp4" {
				filename, err = js.basePath.resolve(js.core.nowFilename("Grid", ".gif"), true)
			} else {
				filename, err = js.basePath.resolve(js.core.nowFilename("Grid", ".mp4"), true)
			}
			if err == nil {
				ani := animator.NewAnimator(cellSize, cellAliveColor, cellDeadColor, cellBorderColor, cellBorders, animationFormat)
				err = ani.Animate(filename, recorder, skipStart, maxFrames, metadata)
				if err != nil {
					err = fmt.Errorf("animation save failed: %w", err)
				}
			}
		}
		return nil, err
	},
	"heatMap": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			val := args[0].ToString().String()
			hmt := logic.HeatMapperTypeFrom(val)
			js.core.setInstrumentationHeatMapper(hmt)
		}
		if js.core.instrumentHeatMap == nil {
			return nil, nil
		}
		return js.core.instrumentHeatMap.Type().String(), nil
	},
	"heatMapSave": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if js.core.instrumentHeatMap != nil {
			var filename string
			var err error
			hmt := js.core.instrumentHeatMap.Type()
			var metadata [][2]string
			if len(args) > 0 {
				filename, err = js.basePath.resolve(args[0].ToString().String(), true)
				if err != nil {
					return nil, err
				}
				var metadataArg map[string]any
				for a := 1; a < len(args) && a < 3; a++ {
					val := args[a].Export()
					switch v := val.(type) {
					case map[string]any:
						metadataArg = v
					case string:
						if hmt == logic.AllHeatMapper {
							hmt = logic.HeatMapperTypeFrom(v)
						}
					}
				}
				for k, v := range metadataArg {
					metadata = append(metadata, [2]string{
						k, fmt.Sprintf("%v", v),
					})
				}
				slices.SortFunc(metadata, func(a, b [2]string) int {
					return strings.Compare(a[0], b[0])
				})
			} else {
				filename, err = js.basePath.resolve(js.core.nowFilename("Heat Map "+hmt.String(), ".png"), true)
				if err != nil {
					return nil, err
				}
			}
			if hmt == logic.AllHeatMapper || hmt == logic.NoHeatMapper {
				hmt = logic.ActivityHeatMapper
			}
			return nil, js.core.saveNamedHeatMapImage(filename, hmt, metadata)
		}
		return nil, nil
	},
	"heatMapImage": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if js.core.instrumentHeatMap != nil {
			hm := js.core.instrumentHeatMap
			all, isAll := hm.(*logic.AllHeatMapInstrument)
			if isAll {
				hm = all.Specific(logic.ActivityHeatMapper)
			}
			cfg := imaging.Config{
				CellSize:    js.core.settings.CellSize,
				Borders:     js.core.settings.CellBorders,
				BorderColor: js.core.settings.CellBorderColor,
			}
			clrs := js.core.settings.HeatMapColors
			if len(args) > 0 {
				// first optional arg is config - inc colors
				arg := args[0].Export()
				if m, ok := arg.(map[string]any); ok {
					opts := jsItemDecoder(m)
					cfg.CellSize = max(opts.integer("cellSize", cfg.CellSize), 1)
					cfg.Borders = opts.bool("borders", cfg.Borders)
					if bc := opts.color("borderColor"); bc != nil {
						cfg.BorderColor = *bc
					}
					if rcv, ok := opts["colors"]; ok {
						if cvs, ok := rcv.([]any); ok && len(cvs) > 1 {
							uclrs := make([]color.NRGBA, 0, len(cvs))
							for _, rcv = range cvs {
								switch v := rcv.(type) {
								case string:
									if clr, ok := parseColorAlpha(v); ok {
										uclrs = append(uclrs, clr)
									}
								case *jsColor:
									uclrs = append(uclrs, v.c)
								}
							}
							if len(uclrs) > 1 {
								clrs = uclrs
							}
						}
					}
				}
				if isAll && len(args) > 1 {
					// second optional arg is heat map type (in case all)
					hmt := logic.HeatMapperTypeFrom(args[1].ToString().String())
					if hmt == logic.AllHeatMapper || hmt == logic.NoHeatMapper {
						hmt = logic.ActivityHeatMapper
					}
					hm = all.Specific(hmt)
				}
			}
			img := imaging.HeatMap(hm, js.core.gridHolder.grid.Height(), js.core.gridHolder.grid.Width(), cfg, clrs)
			return &jsImage{
				jsi: js.jsi,
				img: img,
			}, nil
		}
		return nil, nil
	},
	"heatMapColors": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) >= 2 {
			clrs := make([]color.NRGBA, len(args))
			for i, arg := range args {
				s := arg.ToString().String()
				if clr, ok := parseColor(s); ok {
					clrs[i] = clr
				} else {
					err = fmt.Errorf("invalid color %q", s)
					break
				}
			}
			if err == nil {
				js.core.settings.HeatMapColors = clrs
			}
		} else if len(args) > 0 {
			js.core.settings.HeatMapColors = nil
		}
		result := make([]string, len(js.core.settings.HeatMapColors))
		for i, c := range js.core.settings.HeatMapColors {
			result[i] = fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
		}
		return result, err
	},
	"heatMapDecay": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			a := args[0].Export()
			switch a.(type) {
			case nil:
				js.core.settings.HeatMappingHalfLife = 0.996
			default:
				if v := float32(args[0].ToInteger()) / 10_000; v >= 0 && v <= 1.0 {
					js.core.settings.HeatMappingHalfLife = v
				}
			}
		}
		return int(js.core.settings.HeatMappingHalfLife * 10_000), nil
	},
	"heatMapReveal": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		js.core.stop()
		if len(args) > 0 && args[0].Export() == nil {
			js.core.clearMode()
			return nil, nil
		}
		if js.core.instrumentHeatMap != nil {
			hm := js.core.instrumentHeatMap
			if hm.Type() == logic.AllHeatMapper {
				if all, ok := hm.(*logic.AllHeatMapInstrument); ok {
					hmt := logic.ActivityHeatMapper
					if len(args) > 0 {
						hmt = logic.HeatMapperTypeFrom(args[0].ToString().String())
						if hmt == logic.AllHeatMapper || hmt == logic.NoHeatMapper {
							hmt = logic.ActivityHeatMapper
						}
					}
					js.core.showHeatMapperType = hmt
					hm = all.Specific(hmt)
				}
			}
			js.core.gridHolder.buildHeatMap(hm)
			js.core.mode = heatMapMode
		}
		return nil, nil
	},
	"repeatInstrument": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if js.core.instrumentRepeat != nil {
			return RepeatInstrumentWrapper{core: js.core}, nil
		}
		return nil, nil
	},
	"repeatDetect": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			js.core.setInstrumentationRepeat(args[0].ToBoolean())
		}
		if js.core.instrumentRepeat == nil {
			return nil, nil
		}
		return struct {
			Step       uint64
			Examined   uint64
			FirstStep  uint64
			RepeatStep uint64
			Period     uint64
			Found      bool
		}{
			Step:       js.core.instrumentRepeat.Step,
			Examined:   js.core.instrumentRepeat.Steps,
			FirstStep:  js.core.instrumentRepeat.FirstStep,
			RepeatStep: js.core.instrumentRepeat.RepeatStep,
			Period:     js.core.instrumentRepeat.Period,
			Found:      js.core.instrumentRepeat.Found,
		}, nil
	},
	"variables": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.settings.ShortcutVariables.Clone(), nil
	},
	"variable": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		switch len(args) {
		case 1:
			name := args[0].ToString().String()
			if v, ok := js.core.settings.ShortcutVariables.Get(name); ok {
				return v, nil
			}
		case 2:
			name := args[0].ToString().String()
			if validVariableName(name) {
				val := args[1].Export()
				var vs string
				switch v := val.(type) {
				case string:
					vs = v
				default:
					vs = fmt.Sprintf("%v", v)
				}
				js.core.settings.ShortcutVariables.Set(name, vs)
				return vs, nil
			}
			return nil, fmt.Errorf("invalid variable name %q", name)
		}
		return nil, nil
	},
	"clearVariables": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			for _, arg := range args {
				name := arg.ToString().String()
				js.core.settings.ShortcutVariables.Delete(name)
			}
		} else {
			js.core.settings.ShortcutVariables.DeleteAll()
		}
		return nil, nil
	},
	"sleep": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		ms := 1 * time.Second
		if len(args) > 0 {
			val := args[0].ToInteger()
			ms = time.Duration(val) * time.Millisecond
		}
		time.Sleep(ms)
		return nil, nil
	},
	"clear": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.clear()
		return nil, nil
	},
	"maxAdjacents": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 8 {
				js.core.maximumAdjacents(int(val))
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 8)
			}
		}
		return nil, err
	},
	"randomize": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.Randomization
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		if err == nil {
			js.core.randomize(n)
		}
		return nil, err
	},
	"randomizePopulation": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.Randomization
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		if err == nil {
			js.core.randomizePopulation(n)
		}
		return nil, err
	},
	"randomAdditions": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.Randomization
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		if err == nil {
			js.core.randomAdditions(n)
		}
		return nil, err
	},
	"randomChanges": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.Randomization
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		if err == nil {
			js.core.randomChanges(n)
		}
		return nil, err
	},
	"randomCull": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.Randomization
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val >= 0 && val <= 100 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (%d-%d)", val, 0, 100)
			}
		}
		if err == nil {
			js.core.randomCull(n)
		}
		return nil, err
	},
	"snapshot": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.snapshot()
		return nil, nil
	},
	"snapshots": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		count := -1
		if len(args) > 0 {
			count = int(args[0].ToInteger())
		}
		result := make([]map[string]any, 0)
		for i := 0; i < len(js.core.snapshots); i++ {
			step := uint64(0)
			if i < len(js.core.snapshotsStep) {
				step = js.core.snapshotsStep[i]
			}
			result = append(result, map[string]any{
				"step":    step,
				"pattern": js.core.snapshots[i],
			})
		}
		if count > 0 && count < len(result)-1 {
			result = result[len(result)-count:]
		}
		return result, nil
	},
	"undoToSnapshot": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.undoToSnapshot()
		return nil, nil
	},
	"replaySnapshot": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.replaySnapshot()
		return nil, nil
	},
	"run": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.start()
		return nil, nil
	},
	"running": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.running, nil
	},
	"changes": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.changes.Load(), nil
	},
	"hertz": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.hertz.Load(), nil
	},
	"stop": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.stop()
		return nil, nil
	},
	"step": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.step(), nil
	},
	"stepCount": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.gridHolder.grid.StepCount.Load(), nil
	},
	"stepAhead": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.StepAheadBy
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val > 0 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (min %d)", val, 1)
			}
		}
		if err == nil {
			js.core.stepAheadBy(n)
		}
		return nil, err
	},
	"stepBack": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		n := js.core.settings.SkipBackBy
		if len(args) > 0 {
			val := args[0].ToInteger()
			if val > 0 {
				n = int(val)
			} else {
				err = fmt.Errorf("value %d is out of range (min %d)", val, 1)
			}
		}
		if err == nil {
			js.core.skipBackBy(n)
		}
		return nil, err
	},
	"runRecipe": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			arg := args[0].Export()
			switch v := arg.(type) {
			case string:
				var filename string
				if filename, err = js.basePath.resolve(v, false); err == nil {
					err = js.core.runRecipeFile(filename)
				}
			case map[string]any:
				var data []byte
				if data, err = json.Marshal(v); err == nil {
					recipe := &recipes.Recipe{}
					if err = json.Unmarshal(data, recipe); err == nil {
						if err = recipe.Validate(""); err == nil {
							err = js.core.runRecipe(recipe)
						}
					}
				}
			}
		} else if js.core.gridRecipes != nil {
			js.core.stop()
			err = js.core.gridRecipes.runRecipe()
		}
		return err == nil, err
	},
	"status": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			val := args[0].ToString().String()
			js.core.setShortcutsStatus(val, nil, true)
		} else {
			js.core.setShortcutsStatus("", nil, true)
		}
		return nil, nil
	},
	"population": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		return js.core.population(), nil
	},
	"exportImage": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var filename string
		var err error
		var metadata [][2]string
		if len(args) > 0 {
			filename, err = js.basePath.resolve(args[0].ToString().String(), true)
			if err != nil {
				return nil, err
			}
			if len(args) > 1 {
				val := args[1].Export()
				if metadataArg, ok := val.(map[string]any); ok {
					for k, v := range metadataArg {
						metadata = append(metadata, [2]string{
							k, fmt.Sprintf("%v", v),
						})
					}
					slices.SortFunc(metadata, func(a, b [2]string) int {
						return strings.Compare(a[0], b[0])
					})
				}
			}
		} else {
			filename, err = js.basePath.resolve(js.core.nowFilename("Grid", ".png"), true)
			if err != nil {
				return nil, err
			}
		}
		return nil, js.core.exportImageName(filename, metadata)
	},
	"export": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var filename string
		var err error
		if len(args) > 0 {
			filename, err = js.basePath.resolve(args[0].ToString().String(), true)
		} else {
			filename, err = js.basePath.resolve(js.core.nowFilename("Grid Export", ".rle"), true)
		}
		if err != nil {
			return nil, err
		}
		return nil, js.core.exportName(filename)
	},
	"newMetaRule": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		var mr meta.Evaluator
		if len(args) > 0 {
			mrs := args[0].ToString().String()
			if named, ok := js.core.settings.MetaRules[mrs]; ok {
				mrs = named
			}
			mr, err = meta.ParseRule(mrs)
		}
		return mr, err
	},
	"collectedRules": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		rules := make([]logic.Rule, 0, len(js.core.settings.CollectedRules))
		for p := range js.core.settings.CollectedRules {
			if rule, err := logic.NewRuleFromPermutation(p); err == nil {
				rules = append(rules, rule)
			}
		}
		slices.SortFunc(rules, func(a, b logic.Rule) int {
			if a.Permutation() < b.Permutation() {
				return -1
			} else if a.Permutation() > b.Permutation() {
				return 1
			}
			return 0
		})
		return rules, nil
	},
	"addCollectedRule": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].Export()
			switch v := val.(type) {
			case string:
				if rule, ok := logic.Rules[v]; ok {
					js.core.settings.CollectedRules[rule.Permutation()] = true
				} else if rule, err = logic.NewRuleRle("", v); err == nil {
					js.core.settings.CollectedRules[rule.Permutation()] = true
				}
			case int64:
				var rule logic.Rule
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					js.core.settings.CollectedRules[rule.Permutation()] = true
				}
			case *logic.Rule:
				js.core.settings.CollectedRules[v.Permutation()] = true
			case logic.Rule:
				js.core.settings.CollectedRules[v.Permutation()] = true
			}
		} else {
			js.core.settings.CollectedRules[js.core.gridHolder.grid.Rule().Permutation()] = true
		}
		return nil, err
	},
	"removeCollectedRule": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			val := args[0].Export()
			switch v := val.(type) {
			case string:
				if rule, ok := logic.Rules[v]; ok {
					delete(js.core.settings.CollectedRules, rule.Permutation())
				} else if rule, err = logic.NewRuleRle("", v); err == nil {
					delete(js.core.settings.CollectedRules, rule.Permutation())
				}
			case int64:
				var rule logic.Rule
				if rule, err = logic.NewRuleFromPermutation(int(v)); err == nil {
					delete(js.core.settings.CollectedRules, rule.Permutation())
				}
			case *logic.Rule:
				delete(js.core.settings.CollectedRules, v.Permutation())
			case logic.Rule:
				delete(js.core.settings.CollectedRules, v.Permutation())
			}
		} else {
			delete(js.core.settings.CollectedRules, js.core.gridHolder.grid.Rule().Permutation())
		}
		return nil, err
	},
	"ruleCollected": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		result := false
		if len(args) > 0 {
			val := args[0].Export()
			switch v := val.(type) {
			case *logic.Rule:
				result = js.core.settings.CollectedRules[v.Permutation()]
			case logic.Rule:
				result = js.core.settings.CollectedRules[v.Permutation()]
			case string:
				var rule logic.Rule
				if rule, err = logic.NewRuleRle("", v); err == nil {
					result = js.core.settings.CollectedRules[rule.Permutation()]
				}
			case int64:
				result = js.core.settings.CollectedRules[int(v)]
			}
		} else {
			result = js.core.settings.CollectedRules[js.core.gridHolder.grid.Rule().Permutation()]
		}
		return result, err
	},
	"clearCollectedRules": func(js *javascript, _ []goja.Value, _ bool) (any, error) {
		js.core.settings.CollectedRules = make(map[int]bool)
		return nil, nil
	},
	"patterns": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		items := make([]patterns.Pattern, 0)
		if len(args) > 0 {
			name := strings.ToLower(args[0].ToString().String())
			for _, pattern := range patterns.Library.Filtered([]func(p patterns.Pattern) bool{
				func(p patterns.Pattern) bool {
					return strings.Contains(strings.ToLower(p.Name), name)
				}}) {
				items = append(items, pattern)
			}
		} else {
			for _, pattern := range patterns.Library.All() {
				items = append(items, pattern)
			}
		}
		return items, nil
	},
	"patternFromGrid": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		js.core.stop()
		var result patterns.Pattern
		var err error
		if len(args) >= 4 {
			col := int(args[0].ToInteger())
			row := int(args[1].ToInteger())
			wd := int(args[2].ToInteger())
			ht := int(args[3].ToInteger())
			result = patterns.NewPatternFromGridPortion(js.core.gridHolder.grid, row, col, ht, wd)
		} else {
			result, err = patterns.NewPatternFromGrid(js.core.gridHolder.grid)
		}
		return result, err
	},
	"savePatternImage": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			p := args[0].Export()
			var pattern patterns.Pattern
			switch pt := p.(type) {
			case patterns.Pattern:
				pattern = pt
			case *patterns.Pattern:
				pattern = *pt
			default:
				return nil, errors.New("not a pattern arg")
			}
			cs := js.core.settings.CellSize
			b := js.core.settings.CellBorders
			ac := js.core.settings.CellAliveColor
			dc := js.core.settings.CellDeadColor
			bc := js.core.settings.CellBorderColor
			var filename string
			var metadata [][2]string
			if len(args) > 1 {
				filename, err = js.basePath.resolve(args[1].ToString().String(), true)
				if len(args) > 2 {
					val := args[2].Export()
					if metadataArg, ok := val.(map[string]any); ok {
						for k, v := range metadataArg {
							metadata = append(metadata, [2]string{
								k, fmt.Sprintf("%v", v),
							})
						}
						slices.SortFunc(metadata, func(a, b [2]string) int {
							return strings.Compare(a[0], b[0])
						})
					}
					if len(args) > 3 {
						ov := args[3].Export()
						if mv, ok := ov.(map[string]any); ok {
							ops := jsItemDecoder(mv)
							cs = max(ops.integer("cellSize", cs), 1)
							b = ops.bool("borders", b)
							if c := ops.color("aliveColor"); c != nil {
								ac = *c
							}
							if c := ops.color("deadColor"); c != nil {
								dc = *c
							}
							if c := ops.color("borderColor"); c != nil {
								bc = *c
							}
						}
					}
				}
			} else {
				filename, err = js.basePath.resolve(js.core.nowFilename("Pattern", ".png"), true)
			}
			if err != nil {
				return nil, err
			}
			var f *os.File
			if f, err = saveFile(filename, false); err == nil {
				defer func() {
					_ = f.Close()
				}()
				img := imaging.PatternImagePaletted(pattern, imaging.Config{
					CellSize:    cs,
					Borders:     b,
					AliveColor:  ac,
					DeadColor:   dc,
					BorderColor: bc,
				})
				err = imaging.PngEncode(f, img, metadata)
			}
		} else {
			err = errors.New("first arg must be a pattern")
		}
		return nil, err
	},
	"addCapturedPattern": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			p := args[0].Export()
			var pattern patterns.Pattern
			switch pt := p.(type) {
			case patterns.Pattern:
				pattern = pt
			case *patterns.Pattern:
				pattern = *pt
			default:
				return nil, errors.New("not a pattern arg")
			}
			js.core.statusBar.menuPopup.capturedPatternsPopout.addCapturedPattern(pattern, false)
		}
		return nil, nil
	},
	"newPattern": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		switch len(args) {
		case 1:
			//rle
			rle := args[0].ToString().String()
			if pattern, err := patterns.PatternRleDecoder(strings.NewReader(rle)); err == nil {
				return pattern, nil
			} else {
				return nil, err
			}
		case 3:
			//width,height,cells
			width := int(args[0].ToInteger())
			if width < 0 {
				return nil, errors.New("width must be greater than zero")
			}
			height := int(args[1].ToInteger())
			if height < 0 {
				return nil, errors.New("height must be greater than zero")
			}
			cellsArg := args[2].Export()
			cells := make([]bool, width*height)
			switch cat := cellsArg.(type) {
			case []uint8:
				if len(cat) != width*height {
					return nil, errors.New("cells data length must be width X height")
				}
				for i := range width * height {
					cells[i] = cat[i] != 0
				}
			case []any:
				if len(cat) != width*height {
					return nil, errors.New("cells data length must be width X height")
				}
				for i := range width * height {
					switch ct := cat[i].(type) {
					case bool:
						cells[i] = ct
					case int64, int:
						cells[i] = ct != 0
					case float64, float32:
						cells[i] = ct != 0
					case string:
						if b, err := strconv.ParseBool(ct); err == nil {
							cells[i] = b
						}
					}
				}
			case string:
				if len(cat) != width*height {
					return nil, errors.New("cells data length must be width X height")
				}
				for i, ch := range []byte(cat) {
					cells[i] = ch == '1' || ch == 'X'
				}
			default:
				return nil, errors.New("invalid cells argument type")
			}
			if pattern, err := patterns.NewPattern("", width, cells); err == nil {
				return pattern, nil
			} else {
				return nil, err
			}
		default:
			return nil, errors.New("expected 1 or 3 arguments")
		}
	},
	"drawPattern": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 2 {
			x := int(args[0].ToInteger())
			y := int(args[1].ToInteger())
			val := args[2].Export()
			var pattern patterns.Pattern
			switch v := val.(type) {
			case string:
				if p, err := patterns.PatternRleDecoder(strings.NewReader(v)); err == nil {
					pattern = p
				} else {
					return nil, err
				}
			case patterns.Pattern:
				pattern = v
			}
			rot := patterns.Rotate0
			if len(args) > 3 {
				val := args[3].ToInteger()
				rot = patterns.Rotation((val / 90) % 4)
			}
			interlaced := false
			if len(args) > 4 {
				interlaced = args[4].ToBoolean()
			}
			js.core.stop()
			js.core.resetInstrumentation()
			js.core.gridHolder.grid.StepCount.Store(0)
			pattern.Draw(js.core.gridHolder.grid, y, x, rot, interlaced)
			window.Invalidate()
		}
		return nil, nil
	},
	"cell": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 1 {
			x := int(args[0].ToInteger())
			y := int(args[1].ToInteger())
			if len(args) > 2 {
				alive := args[2].ToBoolean()
				js.core.stop()
				js.core.resetInstrumentation()
				js.core.gridHolder.grid.StepCount.Store(0)
				return js.core.gridHolder.grid.SetCell(y, x, alive), nil
			}
			return js.core.gridHolder.grid.GetCell(y, x), nil
		}
		return nil, nil
	},
	"prompt": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		prompt := ""
		replies := make([]string, 0)
		if len(args) > 0 {
			prompt = args[0].ToString().String()
			for i := 1; i < len(args); i++ {
				replies = append(replies, args[i].ToString().String())
			}
		}
		js.core.shortcutPrompt, err = newShortcutPrompt(js.core, prompt, replies...)
		if js.core.shortcutPrompt != nil {
			window.Invalidate()
			reply := js.core.shortcutPrompt.wait()
			return reply, nil
		}
		return nil, err
	},
	"promptMenu": func(js *javascript, args []goja.Value, constructor bool) (any, error) {
		var err error
		if len(args) > 1 {
			prompt := args[0].ToString().String()
			var callback func(goja.FunctionCall) goja.Value
			options := make([]string, 0)
			selected := 0
			optsStart := 1
			secondArg := args[1].Export()
			switch at := secondArg.(type) {
			case nil:
				optsStart++
			case int:
				selected = at
				optsStart++
			case int64:
				selected = int(at)
				optsStart++
			case float64:
				optsStart++
				if !math.IsNaN(at) {
					selected = int(at)
				}
			}
			if optsStart < len(args) {
				thirdArg := args[optsStart].Export()
				if cb, ok := thirdArg.(func(goja.FunctionCall) goja.Value); ok {
					callback = cb
					optsStart++
				}
				for i := optsStart; i < len(args); i++ {
					if opt := args[i].ToString().String(); len(opt) > 0 {
						options = append(options, opt)
					}
				}
			}
			if len(options) > 0 {
				var menu *shortcutPromptMenu
				if menu, err = newShortcutPromptMenu(js, prompt, selected, callback, options...); menu != nil {
					if constructor {
						return menu, nil
					}
					if js.core.javascriptPromptsActive() {
						return nil, errors.New("prompt already active")
					}
					js.core.shortcutPromptMenu = menu
					window.Invalidate()
					reply := js.core.shortcutPromptMenu.wait()
					return reply, nil
				}
			}
		}
		return -1, err
	},
	"promptDialog": func(js *javascript, args []goja.Value, constructor bool) (any, error) {
		var err error
		if len(args) > 1 {
			prompt := args[0].ToString().String()
			d := args[1].Export()
			if def, ok := d.([]any); ok {
				var dlg *shortcutPromptDialog
				if dlg, err = newShortcutPromptDialog(js, prompt, def); dlg != nil {
					if constructor {
						return dlg, err
					}
					if js.core.javascriptPromptsActive() {
						return nil, errors.New("prompt already active")
					}
					js.core.shortcutPromptDialog = dlg
					window.Invalidate()
					reply := js.core.shortcutPromptDialog.wait()
					return reply, nil
				}
			} else {
				err = errors.New("expected dialog definition as array")
			}
		}
		return nil, err
	},
	"buttonAssign": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var result any
		if len(args) > 0 {
			btn := args[0].ToString().String()
			if isValidButton(btn) {
				if len(args) > 1 {
					second := args[1].Export()
					switch at := second.(type) {
					case string:
						if len(at) == 0 {
							delete(js.core.settings.ExtraButtons, btn)
						} else if _, ok := js.core.settings.Shortcuts[at]; ok {
							js.core.settings.ExtraButtons[btn] = at
						}
					case nil:
						delete(js.core.settings.ExtraButtons, btn)
					}
					result = js.core.settings.ExtraButtons[btn]
				} else {
					result = js.core.settings.ExtraButtons[btn]
				}
			}
		} else {
			result = maps.Clone(js.core.settings.ExtraButtons)
		}
		return result, nil
	},
	"shortcuts": func(js *javascript, args []goja.Value, _ bool) (result any, err error) {
		if len(args) > 0 {
			name := args[0].ToString().String()
			if len(args) > 1 {
				val := args[1].Export()
				switch vt := val.(type) {
				case nil:
					delete(js.core.settings.Shortcuts, name)
				case string:
					vt = strings.ReplaceAll(strings.ReplaceAll(vt, "\r\n", "\n"), "\r", "\n")
					js.core.settings.Shortcuts[name] = strings.Split(vt, "\n")
				case []any:
					sc := make([]string, 0, len(vt))
					for _, l := range vt {
						switch lt := l.(type) {
						case nil:
							sc = append(sc, "")
						case string:
							sc = append(sc, lt)
						default:
							sc = append(sc, fmt.Sprintf("%v", lt))
						}
					}
					js.core.settings.Shortcuts[name] = sc
				}
			}
			if sc, ok := js.core.settings.Shortcuts[name]; ok {
				result = sc
			}
		} else {
			list := make([]string, 0, len(js.core.settings.Shortcuts))
			for k := range js.core.settings.Shortcuts {
				list = append(list, k)
			}
			slices.Sort(list)
			result = list
		}
		return result, err
	},
	// console...
	"console.log": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		switch {
		case len(args) == 1:
			msg := consoleFormat(args[0].Export())
			_, _ = js.core.shortcutLogger.Write([]byte(msg))
		case len(args) > 1:
			var sb strings.Builder
			for _, arg := range args {
				if sb.Len() > 0 {
					sb.WriteString(" ")
				}
				sb.WriteString(consoleFormat(arg.Export()))
			}
			sb.WriteString("\n")
			_, _ = js.core.shortcutLogger.Write([]byte(sb.String()))
		}
		return nil, nil
	},
	"console.error": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		switch {
		case len(args) == 1:
			err = errors.New(consoleFormat(args[0].Export()))
		case len(args) > 1:
			var sb strings.Builder
			for _, arg := range args {
				if sb.Len() > 0 {
					sb.WriteString(" ")
				}
				sb.WriteString(consoleFormat(arg.Export()))
			}
			err = errors.New(sb.String())
		}
		js.core.shortcutErrorLogger.Error(err, nil, jsCallInfo(js.rt, "console.error")...)
		return nil, nil
	},
	"console.warn": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var msg string
		switch {
		case len(args) == 1:
			msg = consoleFormat(args[0].Export())
		case len(args) > 1:
			var sb strings.Builder
			for _, arg := range args {
				if sb.Len() > 0 {
					sb.WriteString(" ")
				}
				sb.WriteString(consoleFormat(arg.Export()))
			}
			msg = sb.String()
		}
		js.core.shortcutErrorLogger.Warn(msg, nil, jsCallInfo(js.rt, "console.warn")...)
		return nil, nil
	},
	// files...
	"files.read": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			path := args[0].ToString().String()
			if path, err = js.basePath.resolve(path, false); err == nil {
				var data []byte
				if data, err = os.ReadFile(path); err == nil {
					return string(data), nil
				}
			}
		}
		return nil, err
	},
	"files.write": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			path := args[0].ToString().String()
			var data []byte
			if len(args) > 1 {
				data = []byte(args[1].ToString().String())
			}
			if path, err = js.basePath.resolve(path, true); err == nil {
				if err = os.WriteFile(path, data, 0644); err == nil {
					return true, nil
				}
			}
		}
		return nil, err
	},
	"files.append": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 1 {
			path := args[0].ToString().String()
			data := []byte(args[1].ToString().String())
			if path, err = js.basePath.resolve(path, true); err == nil {
				var f *os.File
				if f, err = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
					defer func() {
						_ = f.Close()
					}()
					if _, err = f.Write(data); err == nil {
						return true, nil
					}
				}
			}
		}
		return nil, err
	},
	"files.walk": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 1 {
			root := args[0].ToString().String()
			if root, err = js.basePath.resolve(root, false); err == nil {
				fnArg := args[1]
				if fn, ok := goja.AssertFunction(fnArg); ok {
					showDirs := true
					if len(args) > 2 {
						showDirs = args[2].ToBoolean()
					}
					// check that the root exists and is a dir (which filepath.WalkDir() does not do)...
					var fi os.FileInfo
					if fi, err = os.Stat(root); err == nil && fi.IsDir() {
						firstDir := true
						err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
							isDir := d.IsDir()
							switch {
							case isDir && firstDir:
								firstDir = false
								return nil
							case isDir && !showDirs:
								return filepath.SkipDir
							}
							info := map[string]any{
								"path":  filepath.Dir(path),
								"name":  d.Name(),
								"isDir": isDir,
							}
							retVal, cErr := fn(goja.Undefined(), js.rt.ToValue(info))
							if retVal.ToBoolean() {
								if isDir {
									return filepath.SkipDir
								}
								return filepath.SkipAll
							}
							return cErr
						})
					} else if err == nil {
						err = fmt.Errorf("path %q is not a directory", root)
					}
				} else {
					err = errors.New("expected function argument")
				}
			}
		}
		return nil, err
	},
	"files.info": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		if len(args) > 0 {
			path := args[0].ToString().String()
			if path, err = js.basePath.resolve(path, false); err == nil {
				var fi os.FileInfo
				if fi, err = os.Stat(path); err == nil {
					size := fi.Size()
					if fi.IsDir() {
						size = 0
					}
					return map[string]any{
						"name":    fi.Name(),
						"path":    filepath.Dir(path),
						"size":    size,
						"isDir":   fi.IsDir(),
						"modTime": fi.ModTime().Format(time.RFC3339),
					}, nil
				} else if os.IsNotExist(err) {
					err = nil
				}
			}
		}
		return nil, err
	},
	"files.mkdirs": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		var result any
		if len(args) > 0 {
			path := args[0].ToString().String()
			if path, err = js.basePath.resolve(path, false); err == nil {
				result = path
				err = os.MkdirAll(path, 0o755)
			}
		}
		return result, err
	},
	"files.base": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		var result any
		if len(args) > 0 {
			path := args[0].ToString().String()
			if path, err = js.basePath.resolve(path, false); err == nil {
				result = filepath.Base(path)
			}
		}
		return result, err
	},
	"files.dir": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		var err error
		var result any
		if len(args) > 0 {
			path := args[0].ToString().String()
			if path, err = js.basePath.resolve(path, false); err == nil {
				result = filepath.Dir(path)
			}
		}
		return result, err
	},
	"files.select": func(js *javascript, args []goja.Value, _ bool) (any, error) {
		reply := make(chan string)
		title := "Select File"
		var allowExts []string
		allowDir := false
		if len(args) > 0 {
			if s := args[0].ToString().String(); s != "" {
				title = s
			}
			if len(args) > 1 {
				allowDir = args[1].ToBoolean()
				for a := 2; a < len(args); a++ {
					allowExts = append(allowExts, args[a].ToString().String())
				}
			}
		}
		js.core.showFileFinder(title, allowExts, allowDir,
			func(path string) {
				reply <- path
			},
			func() {
				close(reply)
			})
		for {
			select {
			case path, ok := <-reply:
				if ok {
					return path, nil
				}
				return nil, nil
			}
		}
	},
	// utility...
	"atob": func(_ *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			s := strings.Join(strings.Fields(args[0].ToString().String()), "")
			data, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				data, err = base64.RawStdEncoding.DecodeString(s)
			}
			return string(data), err
		}
		return nil, nil
	},
	"btoa": func(_ *javascript, args []goja.Value, _ bool) (any, error) {
		if len(args) > 0 {
			s := args[0].ToString().String()
			return base64.StdEncoding.EncodeToString([]byte(s)), nil
		}
		return nil, nil
	},
}

var jsConstructors = map[string]func(*javascript, []goja.Value) (any, error){
	"Image": func(js *javascript, args []goja.Value) (any, error) {
		if len(args) > 1 {
			wd := max(args[0].ToInteger(), 0)
			ht := max(args[1].ToInteger(), 0)
			var palette color.Palette
			if len(args) > 2 {
				// palette colors...
				for _, arg := range args[2:] {
					v := arg.Export()
					switch vt := v.(type) {
					case string:
						if c, ok := parseColorAlpha(vt); ok {
							palette = append(palette, c)
						}
					}
				}
			}
			if len(palette) > 0 {
				return &jsImage{
					jsi:      js.jsi,
					paletted: true,
					palette:  palette,
					imgP:     image.NewPaletted(image.Rectangle{Max: image.Point{X: int(wd), Y: int(ht)}}, palette),
				}, nil
			}
			return &jsImage{
				jsi: js.jsi,
				img: image.NewNRGBA(image.Rectangle{Max: image.Point{X: int(wd), Y: int(ht)}}),
			}, nil
		}
		return nil, nil
	},
	"Color": func(js *javascript, args []goja.Value) (any, error) {
		c := color.NRGBA{A: 0xff}
		if len(args) > 0 {
			first := args[0].Export()
			switch ft := first.(type) {
			case string:
				if sc, ok := parseColorAlpha(ft); ok {
					c = sc
				} else if nc, ok := colornames.Map[strings.ReplaceAll(strings.ToLower(ft), " ", "")]; ok {
					c.R, c.G, c.B = nc.R, nc.G, nc.B
				}
			case map[string]any:
				mv := jsItemDecoder(ft)
				for k := range mv {
					switch strings.ToLower(k) {
					case "r", "red":
						c.R = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "g", "green":
						c.G = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "b", "blue":
						c.B = uint8(min(max(mv.integer(k, 0), 0), 255))
					case "a", "alpha":
						c.A = uint8(min(max(mv.integer(k, 0), 0), 255))
					}
				}
			default:
				c.R = uint8(min(max(args[0].ToInteger(), 0), 255))
				c.G, c.B = c.R, c.R
				if len(args) > 1 {
					c.G = uint8(min(max(args[1].ToInteger(), 0), 255))
					if len(args) > 2 {
						c.B = uint8(min(max(args[2].ToInteger(), 0), 255))
						if len(args) > 3 {
							c.A = uint8(min(max(args[3].ToInteger(), 0), 255))
						}
					}
				}
			}
		}
		return &jsColor{c: c}, nil
	},
	"Request": func(js *javascript, args []goja.Value) (any, error) {
		if len(args) > 0 {
			method := "GET"
			u := ""
			if len(args) == 1 {
				u = args[0].ToString().String()
			} else {
				method = args[0].ToString().String()
				u = args[1].ToString().String()
			}
			var body io.Reader
			cl := 0
			if len(args) > 2 {
				bs := args[2].ToString().String()
				body = strings.NewReader(bs)
				cl = len(bs)
			}
			if req, err := http.NewRequest(method, u, body); err == nil {
				req.ContentLength = int64(cl)
				return &jsHttpRequest{
					jsh: js.jsh,
					req: req,
				}, nil
			} else {
				return nil, err
			}
		}
		return nil, nil
	},
}

var jsConstructorAlts = map[string]string{
	"newMetaRule":  "MetaRule",
	"newPattern":   "Pattern",
	"newRule":      "Rule",
	"promptDialog": "Dialog",
	"promptMenu":   "Menu",
}

func consoleFormat(v any) string {
	switch vt := v.(type) {
	case nil:
		return "null"
	case string:
		return fmt.Sprintf("%q", vt)
	case bool, int, int64, float32, float64:
		return fmt.Sprintf("%v", v)
	case map[string]any:
		keys := make([]string, 0, len(vt))
		for k := range vt {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		items := make([]string, len(vt))
		for i, k := range keys {
			items[i] = k + ":" + consoleFormat(vt[k])
		}
		return "{" + strings.Join(items, ", ") + "}"
	case []any:
		items := make([]string, len(vt))
		for i, vv := range vt {
			items[i] = consoleFormat(vv)
		}
		return "[" + strings.Join(items, ", ") + "]"
	default:
		rv := reflect.ValueOf(v)
		for rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				return "null"
			}
			rv = rv.Elem()
		}
		if rv.Kind() == reflect.Struct {
			rt := rv.Type()
			var fields []string
			for i := 0; i < rv.NumField(); i++ {
				field := rt.Field(i)
				if !field.IsExported() {
					continue
				}
				fields = append(fields, field.Name+":"+consoleFormat(rv.Field(i).Interface()))
			}
			return "{" + strings.Join(fields, ", ") + "}"
		}
	}
	return fmt.Sprintf("%v", v)
}

type RecordInstrumentWrapper struct {
	core *Core
}

func (r *RecordInstrumentWrapper) FramesCount() int {
	if r.core.instrumentRecord != nil {
		return r.core.instrumentRecord.FramesCount()
	}
	return -1
}

func (r *RecordInstrumentWrapper) InitialGrid() [][]bool {
	if r.core.instrumentRecord != nil {
		return r.core.instrumentRecord.InitialGrid()
	}
	return nil
}

func (r *RecordInstrumentWrapper) InitialGridPattern() *patterns.Pattern {
	if r.core.instrumentRecord != nil {
		initial := r.core.instrumentRecord.InitialGrid()
		height := len(initial)
		width := len(initial[0])
		cells := make([]bool, height*width)
		for row := range height {
			off := row * width
			for col := range width {
				cells[off+col] = initial[row][col]
			}
		}
		if patt, err := patterns.NewPattern("", width, cells); err == nil {
			return &patt
		}
	}
	return nil
}

func (r *RecordInstrumentWrapper) ChangeLocations(offset int, count int) [][][2]int {
	if r.core.instrumentRecord != nil {
		return r.core.instrumentRecord.ChangeLocations(offset, count)
	}
	return nil
}

func (r *RecordInstrumentWrapper) Undo() {
	if r.core.instrumentRecord != nil {
		r.core.instrumentRecord.Undo()
		r.core.gridHolder.grid.Draw()
		window.Invalidate()
	}
}

func (r *RecordInstrumentWrapper) Undos(n int) {
	if r.core.instrumentRecord != nil {
		r.core.instrumentRecord.Undos(n)
		r.core.gridHolder.grid.Draw()
		window.Invalidate()
	}
}

func (r *RecordInstrumentWrapper) Reset() {
	r.core.setInstrumentationRecord(true)
}

type StatisticsInstrumentWrapper struct {
	core *Core
}

func (s *StatisticsInstrumentWrapper) StepsCount() int {
	if s.core.instrumentStatistics != nil {
		return s.core.instrumentStatistics.StepsCount()
	}
	return -1
}

func (s *StatisticsInstrumentWrapper) Latest() *logic.StepStatistic {
	if s.core.instrumentStatistics != nil {
		result := s.core.instrumentStatistics.Latest()
		return &result
	}
	return nil
}

func (s *StatisticsInstrumentWrapper) Stats() []logic.StepStatistic {
	if s.core.instrumentStatistics != nil {
		return s.core.instrumentStatistics.Stats()
	}
	return nil
}

func (s *StatisticsInstrumentWrapper) Since(stepNo uint64) []logic.StepStatistic {
	if s.core.instrumentStatistics != nil {
		raw := s.core.instrumentStatistics.Stats()
		if idx := slices.IndexFunc(raw, func(stat logic.StepStatistic) bool {
			return stat.Step > stepNo
		}); idx != -1 {
			return raw[idx:]
		} else {
			return []logic.StepStatistic{}
		}
	}
	return nil
}

type RepeatInstrumentWrapper struct {
	core *Core
}

func (r *RepeatInstrumentWrapper) Examined() uint64 {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.Steps
	}
	return 0
}

func (r *RepeatInstrumentWrapper) Step() uint64 {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.Step
	}
	return 0
}

func (r *RepeatInstrumentWrapper) FirstStep() uint64 {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.FirstStep
	}
	return 0
}

func (r *RepeatInstrumentWrapper) RepeatStep() uint64 {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.RepeatStep
	}
	return 0
}

func (r *RepeatInstrumentWrapper) Period() uint64 {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.Period
	}
	return 0
}

func (r *RepeatInstrumentWrapper) Found() bool {
	if r.core.instrumentRepeat != nil {
		return r.core.instrumentRepeat.Found
	}
	return false
}

func (r *RepeatInstrumentWrapper) Reset() {
	r.core.setInstrumentationRepeat(true)
}
