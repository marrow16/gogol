package gui

import (
	"bytes"
	"errors"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget"
	"github.com/marrow16/gogol/gui/controls"
	"github.com/marrow16/gogol/imaging"
	"github.com/marrow16/gogol/patterns"
	"image"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type capturedPatternsPopout struct {
	parent         *menuPopup
	core           *Core
	chooser        *controls.Chooser[*patterns.Pattern]
	previewMode    *widget.Enum
	radioPreview   *controls.RadioButton
	radioMetadata  *controls.RadioButton
	radioSource    *controls.RadioButton
	btnSave        *controls.Button
	chkAddLibrary  *controls.Checkbox
	btnPlace       *controls.Button
	btnPaste       *controls.Button
	pasteTag       struct{}
	btnRemove      *controls.Button
	btnClear       *controls.Button
	ruleClick      widget.Clickable
	error          error
	name           *controls.Input
	filename       *controls.Input
	origin         *controls.Input
	comment        *controls.Editor
	column         *controls.NumberInput[int]
	row            *controls.NumberInput[int]
	rle            *controls.Editor
	btnUpdateRle   *controls.Button
	btnRotate      *controls.Button
	btnTrim        *controls.Button
	btnReflectH    *controls.Button
	btnReflectV    *controls.Button
	btnShiftLeft   *controls.Button
	btnShiftRight  *controls.Button
	btnShiftUo     *controls.Button
	btnShiftDown   *controls.Button
	rleError       error
	btnAddPosition *controls.Button
	btnDelPosition *controls.Button
	// pattern identification...
	btnIdentify        *controls.Button
	chkWithPhases      *controls.Checkbox
	identifyStatus     atomic.Int32
	identifying        *patterns.Pattern
	identLibLen        int
	identifyError      error
	identifyHashCount  int
	identifyFound      string
	identifyFoundCount int
	identifyFoundClick widget.Clickable
	index              map[[32]byte][]string
	cachedPattern      *patterns.Pattern
	cachedImage        *image.NRGBA
}

func newCapturedPatternsPopout(p *menuPopup, c *Core) *capturedPatternsPopout {
	result := &capturedPatternsPopout{
		parent:         p,
		core:           c,
		previewMode:    &widget.Enum{Value: previewImage},
		btnSave:        controls.NewButton(theme, "Save"),
		btnPlace:       controls.NewButton(theme, "Place"),
		btnPaste:       controls.NewButton(theme, "Paste RLE"),
		btnRemove:      controls.NewButton(theme, "Remove"),
		btnClear:       controls.NewButton(theme, "Clear"),
		btnAddPosition: controls.NewButton(theme, "Add"),
		btnDelPosition: controls.NewButton(theme, "Remove"),
		btnUpdateRle:   controls.NewButton(theme, "Update"),
		btnRotate:      controls.NewButton(theme, "Rotate"),
		btnTrim:        controls.NewButton(theme, "Trim"),
		btnReflectH:    controls.NewButton(theme, "Reflect H."),
		btnReflectV:    controls.NewButton(theme, "Reflect V."),
		btnShiftLeft:   controls.NewButton(theme, "Left"),
		btnShiftRight:  controls.NewButton(theme, "Right"),
		btnShiftUo:     controls.NewButton(theme, "Up"),
		btnShiftDown:   controls.NewButton(theme, "Down"),
		chkAddLibrary:  controls.NewCheckBox(theme, "Add to library", true),
		btnIdentify:    controls.NewButton(theme, "Identify"),
		chkWithPhases:  controls.NewCheckBox(theme, "With phases", false),
	}
	result.radioPreview = controls.NewRadioButton(theme, result.previewMode, previewImage, "Preview")
	result.radioMetadata = controls.NewRadioButton(theme, result.previewMode, previewMetadata, "Metadata")
	result.radioSource = controls.NewRadioButton(theme, result.previewMode, previewSource, "Rle")
	result.name = controls.NewInput(theme, "", 0, result.updateName)
	result.filename = controls.NewInput(theme, "", 0, result.updateFilename)
	result.origin = controls.NewInput(theme, "", 0, result.updateOrigin)
	result.comment = controls.NewEditor(theme, result.updateComment).MaxShowLines(6)
	result.row = controls.NewNumberInput[int](theme, 4, -9999, 9999, 10, result.updateRow).
		WithSpinner(true)
	result.column = controls.NewNumberInput[int](theme, 4, -9999, 9999, 10, result.updateColumn).
		WithSpinner(true)
	result.chooser = controls.NewChooser[*patterns.Pattern](theme, 38,
		c.settings.CapturedPatterns,
		result.patternSelected,
		func(pattern *patterns.Pattern) string {
			return pattern.String()
		},
	)
	result.rle = controls.NewEditor(theme, result.updateRle).FontSize(0.9).Mono().MaxShowLines(16)
	return result
}

func (p *capturedPatternsPopout) addCapturedPattern(pattern patterns.Pattern, raw bool) {
	name := strconv.Itoa(len(p.core.settings.CapturedPatterns)+1) + " (" + time.Now().Format("2006-01-02 15-04-05") + ")"
	if raw {
		if pattern.Name != "" {
			name = pattern.Name
		} else {
			pattern.Name = name
		}
		if pattern.Rule == nil {
			rule := p.core.gridHolder.grid.Rule()
			pattern.Rule = &rule
		}
		p.core.settings.CapturedPatterns = append(p.core.settings.CapturedPatterns, &pattern)
		p.chooser.ResetItems(p.core.settings.CapturedPatterns)
	} else {
		origin := p.core.settings.Originator
		if len(origin) == 0 {
			origin = "(your name)"
		}
		rule := p.core.gridHolder.grid.Rule()
		p.core.settings.CapturedPatterns = append(p.core.settings.CapturedPatterns,
			&patterns.Pattern{
				Name:        name,
				Width:       pattern.Width,
				Height:      pattern.Height,
				Cells:       slices.Clone(pattern.Cells),
				Comments:    []string{"Captured by GoGoL"},
				Origination: origin,
				Position:    pattern.Position,
				Rule:        &rule,
				Filename:    name + ".rle"})
		p.chooser.ResetItems(p.core.settings.CapturedPatterns)
	}
	p.chooser.SetText(name)
}

func (p *capturedPatternsPopout) updateRleEditor(patt patterns.Pattern) {
	var buf bytes.Buffer
	if err := patterns.PatternRleEncode(patt, &buf); err == nil {
		p.rle.SetText(buf.String())
	}
}

func (p *capturedPatternsPopout) updateName(text string) {
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		if strings.EqualFold(patt.Name+".rle", patt.Filename) {
			patt.Filename = text + ".rle"
			p.filename.SetText(patt.Filename)
		}
		patt.Name = text
		p.updateRleEditor(*patt)
		if p.chooser.Text() != text {
			if text == "" {
				p.chooser.SetText(patt.Filename)
			} else {
				p.chooser.SetText(patt.Name)
			}
		}
	}
}

func (p *capturedPatternsPopout) updateFilename(text string) {
	p.error = nil
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		patt.Filename = text
	}
}

func (p *capturedPatternsPopout) updateOrigin(text string) {
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		patt.Origination = text
		p.updateRleEditor(*patt)
	}
}

func (p *capturedPatternsPopout) updateComment(text string, _ layout.Context) {
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		patt.Comments = strings.Split(text, "\n")
		p.updateRleEditor(*patt)
	}
}

func (p *capturedPatternsPopout) updateRle(text string, _ layout.Context) {
	if c := p.chooser.CurrentItem(); c != nil {
		_, p.rleError = patterns.PatternRleDecoder(strings.NewReader(text))
	}
}

func (p *capturedPatternsPopout) updateRow(n int) {
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		if len(patt.Position) > 1 {
			patt.Position = []int{patt.Position[0], n}
		} else {
			patt.Position = []int{0, n}
		}
		p.updateRleEditor(*patt)
	}
}

func (p *capturedPatternsPopout) updateColumn(n int) {
	if c := p.chooser.CurrentItem(); c != nil {
		patt := *c
		if len(patt.Position) > 1 {
			patt.Position = []int{n, patt.Position[1]}
		} else {
			patt.Position = []int{n, 0}
		}
		p.updateRleEditor(*patt)
	}
}

func (p *capturedPatternsPopout) patternSelected(pattern **patterns.Pattern) {
	p.error = nil
	if pattern != nil {
		patt := *pattern
		p.name.SetText(patt.Name)
		p.filename.SetText(patt.Filename)
		p.origin.SetText(patt.Origination)
		p.comment.SetText(strings.Join(patt.Comments, "\n"))
		if len(patt.Position) > 1 {
			p.column.SetValue(patt.Position[0])
			p.row.SetValue(patt.Position[1])
		}
		var buf bytes.Buffer
		if err := patterns.PatternRleEncode(*patt, &buf); err == nil {
			p.rle.SetText(buf.String())
		} else {
			p.rle.SetText("")
		}
	}
}

func (p *capturedPatternsPopout) layoutNoPatterns(gtx layout.Context) layout.Dimensions {
	const note = "Note: Multiple patterns can be captured in one edit session"
	minX := measureText(gtx, note).Size.X
	return popoutLayout(gtx, flexVertical(30,
		rigidFixedWidth(label("No patterns captured yet."), minX, layout.Center),
		rigidFixedWidth(flexVertical(0,
			rigidLabel("To capture patterns:", 0, 0, 0),
			rigid(inset(0, 0, 8, 0, flexVertical(0,
				rigid(textLabel("1. Start edit mode ("+modKeyName+"E)")),
				rigid(textLabel("2. Mark the pattern area\n\u2007  Hold down shift+arrow keys and then hit Return")),
				rigid(textLabel("3. Come back here to edit/save patterns")),
			))),
		), minX, 0),
		rigidFixedWidth(label(note), minX, layout.Center),
	))
}

func (p *capturedPatternsPopout) savePattern(pattern *patterns.Pattern) {
	if len(pattern.Filename) == 0 {
		p.error = errors.New("No filename specified")
		return
	}
	p.error = nil
	pattern.Filename = strings.TrimSuffix(pattern.Filename, ".rle") + ".rle"
	fn, err := resolveSavePath(pattern.Filename)
	if err != nil {
		p.error = err
		return
	}
	if f, err := saveFile(fn, false); err == nil {
		defer func() {
			_ = f.Close()
		}()
		p.core.settings.Originator = pattern.Origination
		if p.error = patterns.PatternRleEncode(*pattern, f); p.error == nil && p.chkAddLibrary.Checked() {
			patterns.Library.Register(*pattern)
			p.core.settings.AddPattern(fn)
			// remove from list...
			for i, v := range p.core.settings.CapturedPatterns {
				if v == pattern {
					p.core.settings.CapturedPatterns = append(p.core.settings.CapturedPatterns[:i], p.core.settings.CapturedPatterns[i+1:]...)
					break
				}
			}
			p.identLibLen = 0
			p.chooser.ResetItems(p.core.settings.CapturedPatterns)
		}
	} else {
		p.error = err
	}
}

func (p *capturedPatternsPopout) layout(gtx layout.Context) layout.Dimensions {
	if len(p.core.settings.CapturedPatterns) == 0 {
		// no patterns captured yet
		return p.layoutNoPatterns(gtx)
	}
	controls.HandleRadioKeys(gtx, p.radioPreview, p.radioMetadata, p.radioSource)
	m := measureText(gtx, "M")
	currentPattern := p.chooser.CurrentItem()
	p.previewMode.Update(gtx)
	if p.btnSave.Clicked(gtx) {
		if currentPattern != nil {
			p.savePattern(*currentPattern)
			currentPattern = p.chooser.CurrentItem()
		}
	}
	if p.btnRemove.Clicked(gtx) {
		if currentPattern != nil {
			for i, v := range p.core.settings.CapturedPatterns {
				if v == *currentPattern {
					p.core.settings.CapturedPatterns = append(p.core.settings.CapturedPatterns[:i], p.core.settings.CapturedPatterns[i+1:]...)
					break
				}
			}
			p.chooser.ResetItems(p.core.settings.CapturedPatterns)
			p.chooser.SetText("")
		}
	}
	if p.btnClear.Clicked(gtx) {
		p.core.settings.CapturedPatterns = nil
	}
	if p.btnPlace.Clicked(gtx) && currentPattern != nil {
		p.core.startPatternPlace(gtx, *currentPattern, false)
	}
	if p.btnPaste.Clicked(gtx) {
		gtx.Execute(clipboard.ReadCmd{Tag: &p.pasteTag})
	}
	if p.btnAddPosition.Clicked(gtx) {
		if c := p.chooser.CurrentItem(); c != nil {
			patt := *c
			patt.Position = []int{0, 0}
			p.row.SetValue(0)
			p.column.SetValue(0)
			p.updateRleEditor(*patt)
		}
	}
	if p.btnDelPosition.Clicked(gtx) {
		if c := p.chooser.CurrentItem(); c != nil {
			patt := *c
			patt.Position = []int{}
			p.updateRleEditor(*patt)
		}
	}
	if p.btnUpdateRle.Clicked(gtx) {
		if c := p.chooser.CurrentItem(); c != nil {
			patt := *c
			if rPatt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
				if len(rPatt.Name) > 0 {
					patt.Name = rPatt.Name
					p.chooser.SetText(patt.Name)
				}
				patt.Width = rPatt.Width
				patt.Height = rPatt.Height
				patt.Origination = rPatt.Origination
				patt.Cells = rPatt.Cells
				patt.Rule = rPatt.Rule
				patt.Comments = rPatt.Comments
				patt.Position = rPatt.Position
				patt.RelPosition = rPatt.RelPosition
				p.cachedPattern = nil
				p.cachedImage = nil
				p.patternSelected(&patt)
			} else {
				p.rleError = err
			}
		}
	}
	if p.btnTrim.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.Trimmed()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnRotate.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.Rotated(patterns.Rotate90)
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnReflectH.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ReflectHorizontally()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnReflectV.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ReflectVertically()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnShiftLeft.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ShiftedLeft()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnShiftRight.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ShiftedRight()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnShiftUo.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ShiftedUp()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	if p.btnShiftDown.Clicked(gtx) {
		if patt, err := patterns.PatternRleDecoder(strings.NewReader(p.rle.Text())); err == nil {
			cp := patt.Clone()
			pt := patt.ShiftedDown()
			cp.Width = pt.Width
			cp.Height = pt.Height
			cp.Cells = pt.Cells
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(cp, &buf); err == nil {
				p.rle.SetText(buf.String())
			}
		}
	}
	p.readPaste(gtx)
	return popoutLayout(gtx, func(gtx layout.Context) layout.Dimensions {
		dims := flexVertical(10,
			rigid(p.chooser.Layout),
			rigidLeftRight(p.chooser.Width(),
				flexHorizontal(10,
					rigid(p.radioPreview.Layout),
					rigid(p.radioMetadata.Layout),
					rigid(p.radioSource.Layout),
				),
				flexHorizontal(10,
					rigid(p.btnPaste.Layout),
					conditionalRigid(currentPattern != nil, p.btnPlace.Layout, nil),
				),
			),
			rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = int(float32(m.Size.Y) * 15.5)
				gtx.Constraints.Max.X = p.chooser.Width()
				return p.layoutPreview(gtx, p.chooser.Width(), m.Size.Y*15)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				switch {
				case currentPattern == nil:
					return layout.Dimensions{}
				case p.previewMode.Value == previewSource:
					return flexHorizontal(20,
						rigid(p.btnUpdateRle.Layout),
						conditionalRigid(p.rleError != nil, errorLabel(p.rleError),
							flexHorizontal(16,
								rigid(label("  ")),
								rigid(p.btnTrim.Layout),
								rigid(p.btnRotate.Layout),
								rigid(p.btnReflectH.Layout),
								rigid(p.btnReflectV.Layout),
								rigid(p.btnShiftLeft.Layout),
								rigid(p.btnShiftRight.Layout),
								rigid(p.btnShiftUo.Layout),
								rigid(p.btnShiftDown.Layout),
							)))(gtx)
				case p.previewMode.Value == previewMetadata:
					return flexHorizontal(20,
						rigid(p.btnSave.Layout),
						rigid(p.chkAddLibrary.Layout),
						rigid(insetErrorLabel(p.error)),
						conditionalRigid(p.error == nil, p.btnRemove.Layout, nil),
						conditionalRigid(p.error == nil, p.btnClear.Layout, nil))(gtx)
				default:
					return p.layoutIdentifyControls(gtx, *currentPattern)
				}
			}),
		)(gtx)
		p.chooser.LayoutDropdown(gtx)
		return dims
	})
}

func (p *capturedPatternsPopout) readPaste(gtx layout.Context) {
	for {
		evt, ok := gtx.Event(transfer.TargetFilter{
			Target: &p.pasteTag,
			Type:   clipboardReadType,
		})
		if !ok {
			break
		}
		if evt, ok := evt.(transfer.DataEvent); ok {
			r := evt.Open()
			defer func() {
				_ = r.Close()
			}()
			if pattern, err := patterns.NewPatternFromRle(r); err == nil {
				if len(pattern.Name) == 0 {
					pattern.Name = strconv.Itoa(len(p.core.settings.CapturedPatterns)+1) + " (Pasted " + time.Now().Format("2006-01-02 15-04-05") + ")"
				}
				p.core.settings.CapturedPatterns = append(p.core.settings.CapturedPatterns, &pattern)
				p.chooser.ResetItems(p.core.settings.CapturedPatterns)
				p.chooser.SetText(pattern.Name)
			}
		}
	}
}

func (p *capturedPatternsPopout) layoutPreview(gtx layout.Context, maxWd, maxHt int) layout.Dimensions {
	currentPattern := p.chooser.CurrentItem()

	switch {
	case currentPattern == nil:
		return verticalCenter(label("(select a pattern)", text.Middle))(gtx)
	case p.previewMode.Value == previewMetadata:
		return p.layoutPreviewMetadata(*currentPattern, gtx, maxWd, maxHt)
	case p.previewMode.Value == previewSource:
		return p.layoutPreviewSource(*currentPattern, gtx, maxWd, maxHt)
	default:
		return p.layoutPreviewImage(*currentPattern, gtx, maxWd, maxHt)
	}
}

func (p *capturedPatternsPopout) layoutPreviewSource(pattern *patterns.Pattern, gtx layout.Context, _, maxHt int) layout.Dimensions {
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = maxHt, maxHt
	dims := layout.Flex{Axis: layout.Vertical, Gap: 0}.Layout(gtx,
		rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = p.chooser.Width()
			gtx.Constraints.Max.X = p.chooser.Width()
			return p.rle.Layout(gtx)
		}),
	)
	dims.Size.Y = maxHt
	return dims
}

func (p *capturedPatternsPopout) layoutPreviewMetadata(pattern *patterns.Pattern, gtx layout.Context, _, maxHt int) layout.Dimensions {
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = maxHt, maxHt
	labelMax := measureMaxText(gtx, font.Bold, "Size: ", "Filename: ", "Origin: ", "Comment: ", "Position: ")
	if p.ruleClick.Clicked(gtx) && pattern.Rule != nil {
		p.core.setRule(*pattern.Rule)
	}
	var ruleLbl layout.Widget
	if r := pattern.Rule; r != nil {
		ruleLbl = linkLabel(&p.ruleClick, r.Name())
	}
	dims := layout.Flex{Axis: layout.Vertical, Gap: 10, Spacing: layout.SpaceEnd}.Layout(gtx,
		rigid(flexHorizontal(20,
			rigidLabel("Rule:", text.End, font.Bold, labelMax),
			conditionalRigid(ruleLbl != nil, ruleLbl, nil),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Size:", text.End, font.Bold, labelMax),
			flexed(label(strconv.Itoa(pattern.Width)+"w X "+strconv.Itoa(pattern.Height)+"h")),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Position:", text.End, font.Bold, labelMax),
			conditionalFlexed(len(pattern.Position) > 1,
				flexHorizontal(8,
					rigid(label("X:")),
					rigid(p.column.Layout),
					rigid(label("Y:")),
					rigid(p.row.Layout),
					rigid(p.btnDelPosition.Layout),
				),
				flexHorizontal(8,
					rigid(label("(not specified)", font.Italic)),
					rigid(p.btnAddPosition.Layout),
				)),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Name:", text.End, font.Bold, labelMax),
			flexed(p.name.Layout),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Filename:", text.End, font.Bold, labelMax),
			flexed(p.filename.Layout),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Origin:", text.End, font.Bold, labelMax),
			flexed(p.origin.Layout),
		)),
		rigid(flexHorizontal(20,
			rigidLabel("Comment:", text.End, font.Bold, labelMax),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return p.comment.Layout(gtx)
			}),
		)),
	)
	dims.Size.Y = maxHt
	return dims
}

func (p *capturedPatternsPopout) layoutPreviewImage(pattern *patterns.Pattern, gtx layout.Context, maxWd, maxHt int) layout.Dimensions {
	if pattern != p.cachedPattern {
		const minCellSize = 10
		p.cachedPattern = pattern
		if pattern.Width > maxWd || pattern.Height > maxHt {
			img := imaging.PatternImagePaletted(*pattern, imaging.Config{
				CellSize:   1,
				Borders:    false,
				AliveColor: p.core.settings.CellAliveColor,
				DeadColor:  p.core.settings.CellDeadColor,
			})
			scale := min(float32(maxWd)/float32(pattern.Width), float32(maxHt)/float32(pattern.Height))
			p.cachedImage = imaging.ScaleSparse(img, scale)
		} else {
			cellSize := min((maxWd-1)/pattern.Width, (maxHt-1)/pattern.Height)
			p.cachedImage = imaging.PatternImage(*pattern, imaging.Config{
				CellSize:    cellSize,
				Borders:     cellSize > minCellSize,
				AliveColor:  p.core.settings.CellAliveColor,
				DeadColor:   p.core.settings.CellDeadColor,
				BorderColor: p.core.settings.CellBorderColor,
			})
		}
	}
	dims := flexVertical(0,
		rigidImage(p.cachedImage),
	)(gtx)
	dims.Size.Y = maxHt
	return dims
}

const (
	identifyingNone int32 = iota
	identifyingIndexing
	identifyingPhases
	identifyingSearching
	identifyingNotFound
	identifyingFound
)

func (p *capturedPatternsPopout) layoutIdentifyControls(gtx layout.Context, pattern *patterns.Pattern) layout.Dimensions {
	status := p.identifyStatus.Load()
	p.chkWithPhases.Update(gtx)
	if status == identifyingNone || (p.identifying != pattern && (status == identifyingNotFound || status == identifyingFound)) {
		if p.btnIdentify.Clicked(gtx) {
			p.identify(pattern, p.chkWithPhases.Checked())
		}
		return flexHorizontal(20,
			rigid(p.btnIdentify.Layout),
			rigid(p.chkWithPhases.Layout))(gtx)
	} else if p.identifying != pattern {
		return insetLabel("(Identification currently busy)")(gtx)
	}
	switch status {
	case identifyingIndexing:
		return insetLabel("Indexing pattern library...")(gtx)
	case identifyingPhases:
		return insetLabel("Generating pattern phases...")(gtx)
	case identifyingSearching:
		return insetLabel("Searching pattern library...")(gtx)
	case identifyingNotFound:
		if p.btnIdentify.Clicked(gtx) {
			p.identify(pattern, p.chkWithPhases.Checked())
		}
		return flexHorizontal(20,
			rigid(p.btnIdentify.Layout),
			rigid(p.chkWithPhases.Layout),
			rigid(insetLabel("Not found (searched "+strconv.Itoa(p.identifyHashCount)+" hashes)")))(gtx)
	case identifyingFound:
		if p.btnIdentify.Clicked(gtx) {
			p.identify(pattern, p.chkWithPhases.Checked())
		}
		if p.identifyFoundClick.Clicked(gtx) {
			p.parent.showPattern(p.identifyFound)
		}
		return flexVertical(4,
			rigid(flexHorizontal(20,
				rigid(p.btnIdentify.Layout),
				rigid(p.chkWithPhases.Layout),
				rigid(insetLabel("Found "+strconv.Itoa(p.identifyFoundCount)+" (searched "+strconv.Itoa(p.identifyHashCount)+" hashes)")),
			)),
			rigid(linkLabel(&p.identifyFoundClick, p.identifyFound)),
		)(gtx)
	}
	return layout.Dimensions{}
}

func (p *capturedPatternsPopout) identify(pattern *patterns.Pattern, withPhases bool) {
	p.identifyStatus.Store(identifyingIndexing)
	p.identifyError = nil
	p.identifying = pattern
	window.Invalidate()
	go func() {
		searchPattern := pattern.Trimmed()
		l := patterns.Library.Len()
		if p.identLibLen != l {
			p.index = make(map[[32]byte][]string, l)
			for k, v := range patterns.Library.All() {
				trimmed := v.Trimmed()
				h := trimmed.Hash()
				if _, ok := p.index[h]; ok {
					p.index[h] = append(p.index[h], k)
				} else {
					p.index[h] = []string{k}
				}
			}
			p.identLibLen = l
		}
		p.identifyHashCount = -1
		searchHashes := make(map[[32]byte]struct{})
		for _, h := range searchPattern.AllHashes() {
			searchHashes[h] = struct{}{}
		}
		if withPhases {
			p.identifyStatus.Store(identifyingPhases)
			window.Invalidate()
			phases, _ := searchPattern.Phases(100, 10, 4)
			for _, phase := range phases {
				for _, h := range phase.AllHashes() {
					searchHashes[h] = struct{}{}
				}
			}
		}
		p.identifyHashCount = len(searchHashes)
		p.identifyStatus.Store(identifyingSearching)
		window.Invalidate()
		p.identifyFoundCount = 0
		for h := range searchHashes {
			if names, ok := p.index[h]; ok {
				for _, name := range names {
					if p.identifyFoundCount == 0 {
						p.identifyFound = name
					}
					p.identifyFoundCount++
				}
			}
		}
		if p.identifyFoundCount > 0 {
			p.identifyStatus.Store(identifyingFound)
		} else {
			p.identifyStatus.Store(identifyingNotFound)
		}
		window.Invalidate()
	}()
}

func (p *capturedPatternsPopout) hasFocus(gtx layout.Context) bool {
	_, radios := p.previewMode.Focused()
	return radios || p.chooser.IsFocused(gtx) || p.btnSave.IsFocused(gtx) || p.chkAddLibrary.IsFocused(gtx) ||
		p.btnRemove.IsFocused(gtx) || p.btnClear.IsFocused(gtx) || p.btnPlace.IsFocused(gtx) || p.btnPaste.IsFocused(gtx) ||
		p.name.IsFocused(gtx) || p.filename.IsFocused(gtx) ||
		p.origin.IsFocused(gtx) || p.comment.IsFocused(gtx) ||
		p.btnIdentify.IsFocused(gtx) || p.chkWithPhases.IsFocused(gtx) || gtx.Focused(&p.ruleClick) ||
		p.column.IsFocused(gtx) || p.row.IsFocused(gtx) ||
		p.btnAddPosition.IsFocused(gtx) || p.btnDelPosition.IsFocused(gtx) ||
		p.rle.IsFocused(gtx) || p.btnUpdateRle.IsFocused(gtx) ||
		p.btnRotate.IsFocused(gtx) || p.btnTrim.IsFocused(gtx) || p.btnReflectH.IsFocused(gtx) || p.btnReflectV.IsFocused(gtx) ||
		p.btnShiftLeft.IsFocused(gtx) || p.btnShiftRight.IsFocused(gtx) ||
		p.btnShiftUo.IsFocused(gtx) || p.btnShiftDown.IsFocused(gtx)
}

func (p *capturedPatternsPopout) reset() {
	// nothing to reset
}
