package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/marrow16/gogol/gui/builtin_patterns"
	"github.com/marrow16/gogol/logic"
	"github.com/marrow16/gogol/patterns"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func NewSettings() *Settings {
	s := &Settings{
		ScreenHeight:        600,
		ScreenWidth:         900,
		HelpHeight:          600,
		HelpWidth:           800,
		StepDelay:           25,
		StepAheadBy:         2000,
		SkipBackBy:          100,
		Randomization:       15,
		Height:              100,
		Width:               100,
		Zoom:                1.0,
		WrapMode:            logic.WrapAll,
		BoundaryMode:        logic.DeadBoundary,
		Rule:                "B3/S23",
		Rules:               make(map[string]string),
		CellSize:            10,
		CellBorders:         true,
		CellAliveColor:      color.NRGBA{R: 0, G: 0, B: 0, A: 0xff},
		CellDeadColor:       color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		CellBorderColor:     color.NRGBA{R: 240, G: 240, B: 239, A: 255},
		HeatMappingHalfLife: 0.996,
		Shortcuts:           make(map[string][]string),
		ShortcutVariables:   newVariables(),
		ExtraButtons:        make(map[string]string),
		Fps:                 20,
		MetaRules: map[string]string{
			"Plus Worlds": `AllOf(
    B(!2345) / S(+47,!3),
    AnyOf(
        B(+0,!1) / S(!012,-568),
        B(+0,!16) / S(+568,!012),
        B(+07,!1) / S(+568,!012),
        B(+17,!06) / S(+5,-12),
        B(+017,!6) / S(+5,-12,-68),
        B(+1,!067) / S(+5,!0,-12),
        B(+1,!067) / S(+5,!1,-12),
        B(+1,!067) / S(+56,-12),
        B(+01,!678) / S(+5,!0,-12,-68),
        B(+01,!678) / S(+5,!1,-12,-68),
        B(+018,!67) / S(+5,!0,-12,-68),
        B(+018,!67) / S(+5,!1,-12,-68),
        B(+018,!67) / S(+56,!8,-12),
        B(+018,!67) / S(+58,!6,-12)
    )
)`,
		},
		CollectedRules:  make(map[int]bool),
		AnimationFormat: "gif",
		Theme:           "default",
	}
	if path, err := settingsPath(false); err == nil {
		if f, err := os.Open(path); err == nil {
			defer func() {
				_ = f.Close()
			}()
			p := prefs{}
			if err = json.NewDecoder(f).Decode(&p); err == nil {
				s.fromPrefs(p)
			}
		}
	}
	return s
}

func settingsPath(create bool) (string, error) {
	const prefsFilename = "prefs.gui.json"
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "GoGoL")
	if create {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, prefsFilename), nil
}

type Settings struct {
	ScreenHeight        int
	ScreenWidth         int
	HelpHeight          int
	HelpWidth           int
	StepDelay           int
	StepAheadBy         int
	StepAheadSnapshot   bool
	SkipBackBy          int
	Randomization       int
	Height              int
	Width               int
	Zoom                float32
	WrapMode            logic.WrapMode
	BoundaryMode        logic.BoundaryMode
	Rule                string
	CellSize            int
	CellBorders         bool
	CellAliveColor      color.NRGBA
	CellDeadColor       color.NRGBA
	CellBorderColor     color.NRGBA
	HeatMapColors       []color.NRGBA
	KeepCellsOnResize   bool
	Originator          string
	Rules               map[string]string
	Patterns            []string
	PatternLibraries    []string
	PatternsNoBuiltIn   bool
	SelectedPattern     string
	CapturedPatterns    []*patterns.Pattern
	Recipes             []string
	SelectedRecipe      string
	SavedGrid           *logic.Grid
	Recording           bool
	RepeatDetection     bool
	HeatMappingType     string
	HeatMappingHalfLife float32
	Statistics          bool
	Shortcuts           map[string][]string
	ShortcutVariables   *Variables
	ExportImage         bool
	MetaRules           map[string]string
	SelectedMetaRule    string
	CollectedRules      map[int]bool
	AnimationFormat     string
	Fps                 int
	ExtraButtons        map[string]string
	Theme               string
}

func (s *Settings) Save(grid *logic.Grid, zoom float32) {
	if path, err := settingsPath(true); err == nil {
		if f, err := os.Create(path); err == nil {
			defer func() {
				_ = f.Close()
			}()
			fr := make([]int, 0, len(s.CollectedRules))
			for k := range s.CollectedRules {
				fr = append(fr, k)
			}
			capturedPatterns := make([]string, 0, len(s.CapturedPatterns))
			for _, cp := range s.CapturedPatterns {
				var buf bytes.Buffer
				if err := patterns.PatternRleEncode(*cp, &buf); err == nil {
					capturedPatterns = append(capturedPatterns, buf.String())
				}
			}
			slices.Sort(fr)
			hmc := make([]string, 0)
			for _, c := range s.HeatMapColors {
				hmc = append(hmc, fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B))
			}
			p := prefs{
				ScreenHeight:        s.ScreenHeight,
				ScreenWidth:         s.ScreenWidth,
				HelpHeight:          s.HelpHeight,
				HelpWidth:           s.HelpWidth,
				Height:              s.Height,
				Width:               s.Width,
				Zoom:                zoom,
				StepDelay:           s.StepDelay,
				StepAheadBy:         s.StepAheadBy,
				StepAheadSnapshot:   s.StepAheadSnapshot,
				SkipBackBy:          s.SkipBackBy,
				Randomization:       s.Randomization,
				WrapMode:            grid.WrapMode().String(),
				BoundaryMode:        grid.BoundaryMode().String(),
				CellAliveColor:      fmt.Sprintf("#%02X%02X%02X", s.CellAliveColor.R, s.CellAliveColor.G, s.CellAliveColor.B),
				CellDeadColor:       fmt.Sprintf("#%02X%02X%02X", s.CellDeadColor.R, s.CellDeadColor.G, s.CellDeadColor.B),
				CellBorderColor:     fmt.Sprintf("#%02X%02X%02X", s.CellBorderColor.R, s.CellBorderColor.G, s.CellBorderColor.B),
				HeatMapColors:       hmc,
				CellBorders:         s.CellBorders,
				CellSize:            s.CellSize,
				KeepCellsOnResize:   s.KeepCellsOnResize,
				Rule:                grid.Rule().Rle(),
				Rules:               s.Rules,
				Patterns:            s.Patterns,
				PatternLibraries:    s.PatternLibraries,
				PatternsNoBuiltIn:   s.PatternsNoBuiltIn,
				SelectedPattern:     s.SelectedPattern,
				CapturedPatterns:    capturedPatterns,
				Originator:          s.Originator,
				Recipes:             s.Recipes,
				SelectedRecipe:      s.SelectedRecipe,
				Recording:           s.Recording,
				RepeatDetection:     s.RepeatDetection,
				HeatMappingType:     s.HeatMappingType,
				HeatMappingHalfLife: s.HeatMappingHalfLife,
				Statistics:          s.Statistics,
				Shortcuts:           s.Shortcuts,
				ShortcutVariables:   s.ShortcutVariables.Clone(),
				ExportImage:         s.ExportImage,
				MetaRules:           s.MetaRules,
				SelectedMetaRule:    s.SelectedMetaRule,
				CollectedRules:      fr,
				AnimationFormat:     s.AnimationFormat,
				Fps:                 s.Fps,
				ExtraButtons:        s.ExtraButtons,
				Theme:               s.Theme,
			}
			if pattern, err := s.PatternFromGrid(grid); err == nil {
				var buf bytes.Buffer
				if err = patterns.PatternRleEncode(pattern, &buf); err == nil {
					p.Grid = buf.String()
				}
			}
			enc := json.NewEncoder(f)
			enc.SetIndent("", "  ")
			_ = enc.Encode(p)
		}
	}
}

func (s *Settings) PatternFromGrid(grid *logic.Grid) (patterns.Pattern, error) {
	p, err := patterns.NewPatternFromGrid(grid)
	if err == nil {
		rule := grid.Rule()
		p.Rule = &rule
		p.Comments = []string{"Exported from GoGoL (https://github.com/marrow16/gogol)",
			"Wrap mode: " + grid.WrapMode().String(),
			"Boundary mode: " + grid.BoundaryMode().String(),
			"Step: " + strconv.FormatUint(grid.StepCount.Load(), 10),
		}
		p.Origination = s.Originator
	}
	return p, err
}

func LoadPatternsLibrary(path string) (*int, error) {
	count := 0
	_ = filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".rle") {
			if err := LoadPattern(path); err == nil {
				count++
			}
		}
		return nil
	})
	if count > 0 {
		return &count, nil
	}
	return nil, errors.New("No .rle files found")
}

func LoadPattern(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return errors.New("Unable to open file")
	}
	defer func() {
		_ = f.Close()
	}()
	if p, err := patterns.NewPatternFromRle(f); err != nil {
		return err
	} else {
		if p.Name == "" {
			p.Name = filepath.Base(path)
		}
		p.Filename = filepath.Base(path)
		patterns.Library.Register(p)
		//		patterns.PatternLibrary[p.Name] = p
		return nil
	}
}

func (s *Settings) AddPattern(filename string) {
	if ap, err := filepath.Abs(filename); err == nil {
		filename = ap
	}
	if !slices.Contains(s.Patterns, filename) {
		s.Patterns = append(s.Patterns, filename)
	}
}

func (s *Settings) AddPatternLibrary(path string) {
	if ap, err := filepath.Abs(path); err == nil {
		path = ap
	}
	if !slices.Contains(s.PatternLibraries, path) {
		s.PatternLibraries = append(s.PatternLibraries, path)
	}
}

func (s *Settings) AddRecipe(filename string) {
	if ap, err := filepath.Abs(filename); err == nil {
		filename = ap
	}
	if !slices.Contains(s.Recipes, filename) {
		s.Recipes = append(s.Recipes, filename)
	}
}

func (s *Settings) fromPrefs(p prefs) {
	if p.ScreenWidth >= 100 {
		s.ScreenWidth = p.ScreenWidth
	}
	if p.ScreenHeight >= 100 {
		s.ScreenHeight = p.ScreenHeight
	}
	if p.HelpWidth >= 100 {
		s.HelpWidth = p.HelpWidth
	}
	if p.HelpHeight >= 100 {
		s.HelpHeight = p.HelpHeight
	}
	if p.Height > 2 {
		s.Height = p.Height
	}
	if p.Width > 2 {
		s.Width = p.Width
	}
	if p.StepDelay >= 0 {
		s.StepDelay = p.StepDelay
	}
	if p.StepAheadBy > 0 {
		s.StepAheadBy = p.StepAheadBy
	}
	s.StepAheadSnapshot = p.StepAheadSnapshot
	if p.SkipBackBy > 0 {
		s.SkipBackBy = p.SkipBackBy
	}
	if p.Randomization >= 0 && p.Randomization <= 100 {
		s.Randomization = p.Randomization
	}
	s.WrapMode = logic.WrapModeFromString(p.WrapMode, s.WrapMode)
	s.BoundaryMode = logic.BoundaryModeFromString(p.BoundaryMode, s.BoundaryMode)
	if c, ok := parseColor(p.CellAliveColor); ok {
		s.CellAliveColor = c
	}
	if c, ok := parseColor(p.CellDeadColor); ok {
		s.CellDeadColor = c
	}
	if c, ok := parseColor(p.CellBorderColor); ok {
		s.CellBorderColor = c
	}
	if len(p.HeatMapColors) > 0 {
		clrs := make([]color.NRGBA, 0, len(p.HeatMapColors))
		ok := true
		for _, clr := range p.HeatMapColors {
			if c, k := parseColor(clr); k {
				clrs = append(clrs, c)
			} else {
				ok = false
				break
			}
		}
		if ok {
			s.HeatMapColors = clrs
		}
	}
	s.CellBorders = p.CellBorders
	if p.CellSize > 0 {
		s.CellSize = p.CellSize
	}
	if zf := p.Zoom * float32(s.CellSize); zf >= 0.1 {
		s.Zoom = p.Zoom
	}
	if r, err := logic.NewRuleRle("", p.Rule); err == nil {
		s.Rule = r.Rle()
	}
	if p.Rules != nil {
		s.Rules = p.Rules
	}
	s.Patterns = p.Patterns
	s.PatternLibraries = p.PatternLibraries
	s.PatternsNoBuiltIn = p.PatternsNoBuiltIn
	s.SelectedPattern = p.SelectedPattern
	s.Originator = p.Originator
	s.Recipes = p.Recipes
	s.SelectedRecipe = p.SelectedRecipe
	s.Recording = p.Recording
	s.RepeatDetection = p.RepeatDetection
	s.HeatMappingType = p.HeatMappingType
	s.Statistics = p.Statistics
	s.KeepCellsOnResize = p.KeepCellsOnResize
	s.Theme = p.Theme
	if p.HeatMappingHalfLife > 0.5 && p.HeatMappingHalfLife < 1.0 {
		s.HeatMappingHalfLife = p.HeatMappingHalfLife
	}
	if p.Shortcuts != nil {
		s.Shortcuts = p.Shortcuts
	}
	if p.ShortcutVariables != nil {
		s.ShortcutVariables.SetAll(p.ShortcutVariables)
	}
	s.ExportImage = p.ExportImage
	if p.MetaRules != nil {
		s.MetaRules = p.MetaRules
	}
	s.SelectedMetaRule = p.SelectedMetaRule
	for _, fr := range p.CollectedRules {
		s.CollectedRules[fr] = true
	}
	s.AnimationFormat = p.AnimationFormat
	if p.Fps >= 1 {
		s.Fps = p.Fps
	}
	if p.ExtraButtons != nil {
		s.ExtraButtons = p.ExtraButtons
	}
	if len(p.Grid) > 0 {
		if pattern, err := patterns.NewPatternFromRle(strings.NewReader(p.Grid)); err == nil {
			rule := pattern.Rule
			if rule == nil {
				rule = &logic.StandardRule
			}
			if g, err := logic.NewGrid(pattern.Height, pattern.Width, *rule, s.WrapMode, s.BoundaryMode); err == nil {
				s.SavedGrid = g
				pattern.Draw(s.SavedGrid, 0, 0, patterns.Rotate0)
				for _, c := range pattern.Comments {
					if after, ok := strings.CutPrefix(c, "Step: "); ok {
						if n, err := strconv.Atoi(after); err == nil {
							s.SavedGrid.StepCount.Store(uint64(n))
						}
					}
				}
			}
		}
	}
	for _, cp := range p.CapturedPatterns {
		if pattern, err := patterns.PatternRleDecoder(strings.NewReader(cp)); err == nil {
			s.CapturedPatterns = append(s.CapturedPatterns, &pattern)
		}
	}
	libs := slices.Clone(s.PatternLibraries)
	patts := slices.Clone(s.Patterns)
	builtIns := !s.PatternsNoBuiltIn
	go func() {
		if builtIns {
			builtin_patterns.LoadBuiltInPatterns()
		}
		for _, path := range libs {
			_, _ = LoadPatternsLibrary(path)
		}
		for _, path := range patts {
			_ = LoadPattern(path)
		}
	}()
}

type prefs struct {
	ScreenHeight        int                 `json:"screen_height"`
	ScreenWidth         int                 `json:"screen_width"`
	HelpHeight          int                 `json:"help_height"`
	HelpWidth           int                 `json:"help_width"`
	Height              int                 `json:"height"`
	Width               int                 `json:"width"`
	Zoom                float32             `json:"zoom"`
	StepDelay           int                 `json:"step_delay"`
	StepAheadBy         int                 `json:"step_ahead_by"`
	StepAheadSnapshot   bool                `json:"snapshot_before_step_ahead"`
	SkipBackBy          int                 `json:"skip_back_by"`
	Randomization       int                 `json:"randomization"`
	WrapMode            string              `json:"wrap_mode"`
	BoundaryMode        string              `json:"boundary_mode"`
	CellAliveColor      string              `json:"cell_alive_color"`
	CellDeadColor       string              `json:"cell_dead_color"`
	CellBorderColor     string              `json:"cell_border_color"`
	HeatMapColors       []string            `json:"heat_map_colors,omitempty"`
	CellBorders         bool                `json:"cell_borders"`
	CellSize            int                 `json:"cell_size"`
	KeepCellsOnResize   bool                `json:"keep_cells_on_resize"`
	Rule                string              `json:"rule"`
	Rules               map[string]string   `json:"rules,omitempty"`
	Patterns            []string            `json:"patterns,omitempty"`
	PatternLibraries    []string            `json:"pattern_libraries,omitempty"`
	PatternsNoBuiltIn   bool                `json:"patterns_no_built_in"`
	SelectedPattern     string              `json:"selected_pattern,omitempty"`
	CapturedPatterns    []string            `json:"captured_patterns,omitempty"`
	Originator          string              `json:"originator,omitempty"`
	Grid                string              `json:"grid,omitempty"`
	Recipes             []string            `json:"recipes,omitempty"`
	SelectedRecipe      string              `json:"selected_recipe,omitempty"`
	Recording           bool                `json:"recording"`
	RepeatDetection     bool                `json:"repeat_detection"`
	HeatMappingType     string              `json:"heat_mapping_type"`
	HeatMappingHalfLife float32             `json:"heat_mapping_half_life"`
	Statistics          bool                `json:"statistics"`
	Shortcuts           map[string][]string `json:"shortcuts"`
	ShortcutVariables   map[string]string   `json:"shortcut_variables,omitempty"`
	ExportImage         bool                `json:"export_image"`
	MetaRules           map[string]string   `json:"meta_rules"`
	SelectedMetaRule    string              `json:"selected_meta_rule,omitempty"`
	CollectedRules      []int               `json:"collected_rules"`
	AnimationFormat     string              `json:"animation_format"`
	Fps                 int                 `json:"fps"`
	ExtraButtons        map[string]string   `json:"extra_buttons,omitempty"`
	Theme               string              `json:"theme"`
}

var colorRegex = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func parseColor(s string) (c color.NRGBA, ok bool) {
	if !colorRegex.MatchString(s) {
		return c, false
	}
	r, _ := strconv.ParseUint(s[1:3], 16, 8)
	g, _ := strconv.ParseUint(s[3:5], 16, 8)
	b, _ := strconv.ParseUint(s[5:7], 16, 8)
	return color.NRGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: 0xff,
	}, true
}
