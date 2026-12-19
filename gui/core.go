package gui

import (
	"fmt"
	"gioui.org/font"
	"github.com/marrow16/gogol/gui/help"
	"github.com/marrow16/gogol/gui/settings"
	"image/color"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget/material"
	"github.com/marrow16/gogol/logic"
	"github.com/marrow16/gogol/patterns"
)

var (
	core   *Core
	theme  *material.Theme
	window *app.Window
)

func NewCore(s *settings.Settings) (*Core, error) {
	var monoFont *font.Font
	theme, monoFont = newTheme(s)
	/*
		fonts := gofont.Collection()
		theme = material.NewTheme()
		theme.Shaper = text.NewShaper(text.WithCollection(fonts))
		// sync controls styling...
		var monoFont *font.Font
		for _, f := range fonts {
			if f.Font.Typeface == "Go Mono" && f.Font.Weight == font.Normal && f.Font.Style == font.Regular {
				monoFont = &f.Font
				controls.Style.MonoFont = monoFont
				break
			}
		}
		controls.Style.BorderColor = borderColor
		controls.Style.BorderFocusedColor = borderFocusedColor
		controls.Style.BackgroundColor = backgroundColor
		controls.Style.ForegroundColor = foregroundColor
		controls.Style.SelectedColor = selectedColor
		controls.Style.SelectedFocusedColor = selectedFocusedColor

	*/
	core = &Core{
		settings: s,
		monoFont: monoFont,
	}
	var err error
	core.gridHolder, err = newGridHolder(core)
	core.statusBar = newStatusBar(core)
	if s.Recording {
		core.instrumentRecord = logic.NewRecordInstrument(core.gridHolder.grid)
	}
	if s.RepeatDetection {
		core.instrumentRepeat = logic.NewRepeatInstrument(core.gridHolder.grid)
	}
	if s.HeatMappingType != "" {
		core.heatMapperType = logic.HeatMapperTypeFrom(s.HeatMappingType)
		core.instrumentHeatMap = core.heatMapperType.New(core.gridHolder.grid, s.HeatMappingHalfLife)
	}
	if s.Statistics {
		core.instrumentStatistics = logic.NewStatisticsInstrument(core.gridHolder.grid)
	}
	core.setupShortcutLogger()
	core.setupShortcutErrorLogger()
	core.updateInstrumentation()
	return core, err
}

type mode int

const (
	noMode mode = iota
	editMode
	placePatternMode
	heatMapMode
)

func (m mode) String() string {
	switch m {
	case editMode:
		return "Edit Mode (Esc exit)"
	case placePatternMode:
		return "Place (Enter or Esc exit)"
	case heatMapMode:
		return "Heat Map"
	}
	return ""
}

type Core struct {
	settings    *settings.Settings
	monoFont    *font.Font
	windowRect  clip.Rect
	gridHolder  *gridHolder
	statusBar   *statusBar
	gridRecipes *gridRecipesPopout

	mode              mode
	running           bool
	stopRun           chan struct{}
	status            string
	statusExpires     time.Time
	stepAheadQueued   bool
	skipBackQueued    bool
	mutex             sync.Mutex
	hertz             atomic.Uint64
	changes           atomic.Int64
	settingsListeners []func()

	snapshots     []patterns.Pattern
	snapshotsStep []uint64

	instrumentRepeat     *logic.RepeatInstrument
	instrumentRecord     *logic.RecordInstrument
	instrumentHeatMap    logic.HeatMap
	heatMapperType       logic.HeatMapperType
	showHeatMapperType   logic.HeatMapperType
	instrumentStatistics *logic.StatisticsInstrument
	instrumentation      logic.CompositeInstrument

	shortcutMutex        sync.RWMutex
	shortcutRunning      bool
	shortcutPrompt       *shortcutPrompt
	shortcutPromptMenu   *shortcutPromptMenu
	shortcutPromptDialog *shortcutPromptDialog
	shortcutCurrent      string
	shortcutCollectFiles bool
	shortcutFiles        []string
	shortcutFilesName    string
	shortcutStatus       string
	shortcutLogger       *shortcutsLogger
	shortcutErrorLogger  *shortcutsLogger
	// pattern placing...
	placePatternCol, placePatternRow int
	placePatternRotation             patterns.Rotation

	fileFinder *fileFinder
}

func (c *Core) Run(w *app.Window) error {
	window = w
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			c.stop()
			c.settings.Recording = c.instrumentRecord != nil
			c.settings.RepeatDetection = c.instrumentRepeat != nil
			c.settings.HeatMappingType = c.heatMapperType.String()
			c.settings.Statistics = c.instrumentStatistics != nil
			c.settings.Save(c.gridHolder.grid, c.gridHolder.zoom)
			return e.Err
		case app.FrameEvent:
			var ops op.Ops
			gtx := app.NewContext(&ops, e)
			c.windowRect = clip.Rect{Max: gtx.Constraints.Max}
			c.settings.ScreenWidth = int(float32(c.windowRect.Max.X) / gtx.Metric.PxPerDp)
			c.settings.ScreenHeight = int(float32(c.windowRect.Max.Y) / gtx.Metric.PxPerDp)
			if c.fileFinder != nil && c.fileFinder.showing {
				paint.FillShape(gtx.Ops, theme.Bg, c.windowRect.Op())
				c.fileFinder.layout(gtx)
			} else {
				c.handleKeys(gtx)
				paint.FillShape(gtx.Ops, color.NRGBA{R: 147, G: 147, B: 147, A: 255}, c.windowRect.Op())
				layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Flexed(1, c.gridHolder.layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return c.statusBar.layout(gtx, c.windowRect)
					}),
				)
				c.statusBar.showPopups(gtx, c.shortcutRunning)
			}
			e.Frame(gtx.Ops)
		}
	}
}

func (c *Core) settingsChangeListen(fn func()) {
	c.settingsListeners = append(c.settingsListeners, fn)
}

func (c *Core) settingsChanged() {
	for _, fn := range c.settingsListeners {
		fn()
	}
}

func (c *Core) showingHeatMapType() logic.HeatMapperType {
	switch c.showHeatMapperType {
	case logic.AgeHeatMapper, logic.BirthsHeatMapper, logic.FreshnessHeatMapper, logic.LongevityHeatMapper, logic.OccupancyHeatMapper, logic.PhaseParityHeatMapper:
		return c.showHeatMapperType
	}
	c.showHeatMapperType = logic.ActivityHeatMapper
	return c.showHeatMapperType
}

func (c *Core) cycleShowingHeatMapType() {
	c.showHeatMapperType++
	if c.showHeatMapperType < logic.ActivityHeatMapper || c.showHeatMapperType > logic.PhaseParityHeatMapper {
		c.showHeatMapperType = logic.ActivityHeatMapper
	}
}

func (c *Core) clearMode() {
	makeDirty := c.mode == heatMapMode
	c.mode = noMode
	c.status = ""
	c.statusExpires = time.Time{}
	c.changes.Store(0)
	c.gridHolder.overlay = nil
	c.gridHolder.stopEditing()
	if makeDirty {
		c.gridHolder.dirty = true
		c.gridHolder.grid.Draw()
	}
}

var keyFilters = []event.Filter{
	key.Filter{Required: key.ModAlt, Name: ""},
	key.Filter{Name: key.NameEscape},
	key.Filter{Required: key.ModCtrl, Name: "0"},
	key.Filter{Required: key.ModCtrl, Name: "1"},
	key.Filter{Required: key.ModCtrl, Name: "2"},
	key.Filter{Required: key.ModCtrl, Name: "3"},
	key.Filter{Required: key.ModCtrl, Name: "4"},
	key.Filter{Required: key.ModCtrl, Name: "5"},
	key.Filter{Required: key.ModCtrl, Name: "6"},
	key.Filter{Required: key.ModCtrl, Name: "7"},
	key.Filter{Required: key.ModCtrl, Name: "8"},
	key.Filter{Name: key.NameF1},
}

func (c *Core) handleKeys(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(keyFilters...)
		if !ok {
			break
		}
		switch evt := ev.(type) {
		case key.Event:
			if evt.State == key.Press {
				if (c.mode == noMode || c.mode == heatMapMode) && evt.Modifiers == key.ModAlt {
					if c.runShortcut(string(evt.Name)) {
						return
					} else if fn, ok := altCommands[evt.Name]; ok {
						fn(gtx, c)
						return
					}
				}
				switch evt.Name {
				case key.NameEscape:
					switch {
					case c.shortcutRunning && c.shortcutPromptMenu != nil:
						c.shortcutPromptMenu.escape()
					case c.shortcutRunning && c.shortcutPromptDialog != nil:
						c.shortcutPromptDialog.escape()
					case c.shortcutRunning && c.shortcutPrompt != nil:
						c.shortcutPrompt.escape()
					default:
						c.statusBar.showHidePopup(popupNone)
						c.stopShortcuts()
						c.clearMode()
					}
				case "0", "1", "2", "3", "4", "5", "6", "7", "8":
					if evt.Modifiers == key.ModCtrl {
						c.bornChange(string(evt.Name))
					} else if evt.Modifiers == key.ModAlt {
						c.survivesChange(string(evt.Name))
					}
				case key.NameF1, "H":
					c.showHelp(-1)
				default:
					if gtx.Focused(&c.gridHolder.clickable) && (c.gridHolder.editor.active || c.gridHolder.overlay != nil) {
						// in edit mode or place pattern, but we swallowed the key - pass it to grid...
						c.gridHolder.handleKeys(gtx, evt)
					}
				}
			}
		}
	}
}

var popoutsHelpTopic = map[popoutType]help.Topic{
	popoutColors:                 help.Colors,
	popoutSizeWrappingBoundaries: help.SizingWrapping,
	popoutStepping:               help.Stepping,
	popoutCapturedPatterns:       help.CapturedPatterns,
	popoutPatterns:               help.Patterns,
	popoutLoadPatterns:           help.LoadPatterns,
	popoutImportGrid:             help.ImportGrid,
	popoutGridRecipes:            help.GridRecipes,
	popoutInstrumentation:        help.Instrumentation,
	popoutShortcuts:              help.ShortCuts,
	popoutMetaRules:              help.MetaRules,
	popoutCollectedRules:         help.CollectedRules,
}

func (c *Core) showHelp(topic help.Topic) {
	if topic == -1 {
		// try to deduce help topic from mode or currently displayed...
		switch {
		case c.mode == editMode:
			topic = help.Editor
		case c.mode == heatMapMode:
			topic = help.HeatMap
		case c.mode == placePatternMode:
			topic = help.PlacePattern
		case c.statusBar.showingPopup == popupRule:
			topic = help.Rules
		case c.statusBar.showingPopup == popupMenu:
			if t, ok := popoutsHelpTopic[c.statusBar.menuPopup.popoutShowing()]; ok {
				topic = t
			} else {
				topic = help.MainMenu
			}
		}
	}
	help.Show(topic, c.settings)
}

func (c *Core) showFileFinder(title string, allowExts []string, allowDir bool, onSelect func(path string), onCancel func()) {
	if c.fileFinder == nil {
		c.fileFinder = newFileFinder(c)
	}
	c.fileFinder.show(title, allowExts, allowDir, onSelect, onCancel)
	window.Invalidate()
}

func (c *Core) startPatternPlace(gtx layout.Context, pattern *patterns.Pattern, interlaced bool) {
	c.statusBar.showHidePopup(popupNone)
	c.mode = placePatternMode
	pr, pc := c.placePatternRow, c.placePatternCol
	if pr >= c.gridHolder.grid.Height()-1 {
		pr = 0
	}
	if pc >= c.gridHolder.grid.Width()-1 {
		pc = 0
	}
	c.gridHolder.overlay = &overlay{
		pattern:    *pattern,
		row:        pr,
		col:        pc,
		rotation:   c.placePatternRotation,
		interlaced: interlaced,
		moved:      true,
	}
	gtx.Execute(key.FocusCmd{Tag: &c.gridHolder.clickable})
}

func (c *Core) nowFilename(prefix string, extension string) string {
	if c.isShortcutsRunning() {
		var filename string
		shortcutCurrent := c.getShortcutsCurrent()
		curr := strings.Replace(shortcutCurrent, "%hmt", "", 1)
		sp := " "
		if strings.Contains(curr, "%npfx") {
			curr = strings.Replace(curr, "%npfx", "", 1)
			prefix = ""
			sp = ""
		}
		if strings.HasSuffix(shortcutCurrent, "/") {
			filename = strings.ReplaceAll(curr, "%", "") + prefix + extension
		} else {
			filename = strings.ReplaceAll(curr, "%", "") + sp + prefix + extension
		}
		c.addShortcutsCollectFile(filename)
		return filename
	}
	now := time.Now()
	return prefix + " " + now.Format("2006-01-02 15-04-05") + fmt.Sprintf("-%03d", now.Nanosecond()/1e6) + extension
}

var altCommands = map[key.Name]func(gtx layout.Context, c *Core){
	key.NameReturn: func(gtx layout.Context, c *Core) {
		if c.running {
			c.stop()
		} else {
			c.start()
		}
	},
	key.NameEnter: func(gtx layout.Context, c *Core) {
		if c.running {
			c.stop()
		} else {
			c.start()
		}
	},
	key.NameEscape: func(gtx layout.Context, c *Core) {
		c.stop()
	},
	key.NameSpace: func(gtx layout.Context, c *Core) {
		c.step()
	},
	key.NameRightArrow: func(gtx layout.Context, c *Core) {
		c.step()
	},
	key.NameTab: func(gtx layout.Context, c *Core) {
		c.stepAhead()
	},
	key.NameDeleteBackward: func(gtx layout.Context, c *Core) {
		c.skipBack()
	},
	key.NameLeftArrow: func(gtx layout.Context, c *Core) {
		c.stepBack()
	},
	"=": func(gtx layout.Context, c *Core) {
		c.zoomIn()
	},
	"-": func(gtx layout.Context, c *Core) {
		c.zoomOut()
	},
	",": func(gtx layout.Context, c *Core) {
		c.permutationDecrement()
	},
	".": func(gtx layout.Context, c *Core) {
		c.permutationIncrement()
	},
	"[": func(gtx layout.Context, c *Core) {
		c.decreaseGridWidth()
	},
	"]": func(gtx layout.Context, c *Core) {
		c.increaseGridWidth()
	},
	";": func(gtx layout.Context, c *Core) {
		c.decreaseGridHeight()
	},
	"'": func(gtx layout.Context, c *Core) {
		c.increaseGridHeight()
	},
	"C": func(gtx layout.Context, c *Core) {
		c.clear()
	},
	"B": func(gtx layout.Context, c *Core) {
		c.toggleCellBorders()
	},
	"R": func(gtx layout.Context, c *Core) {
		c.randomize()
	},
	"N": func(gtx layout.Context, c *Core) {
		c.randomChanges()
	},
	"M": func(gtx layout.Context, c *Core) {
		c.showMenu()
	},
	"L": func(gtx layout.Context, c *Core) {
		c.showLifeRules()
	},
	"P": func(gtx layout.Context, c *Core) {
		if pattern, interlaced := c.statusBar.menuPopup.patternsPopout.currentPattern(); pattern != nil {
			c.startPatternPlace(gtx, pattern, interlaced)
		}
	},
	"S": func(gtx layout.Context, c *Core) {
		c.snapshot()
	},
	"Z": func(gtx layout.Context, c *Core) {
		c.undoToSnapshot()
	},
	"X": func(gtx layout.Context, c *Core) {
		_ = c.export()
	},
	"E": func(gtx layout.Context, c *Core) {
		c.startEditMode()
		gtx.Execute(key.FocusCmd{Tag: &c.gridHolder.clickable})
	},
	"G": func(gtx layout.Context, c *Core) {
		if c.gridRecipes != nil {
			c.stop()
			c.gridRecipes.runRecipe()
		}
	},
	"H": func(gtx layout.Context, c *Core) {
		if c.mode == heatMapMode && c.heatMapperType == logic.AllHeatMapper && c.instrumentHeatMap != nil {
			c.cycleShowingHeatMapType()
		}
		c.showHeatMap()
	},
}
