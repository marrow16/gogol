package gui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/marrow16/gogol/gui/controls"
	"github.com/marrow16/gogol/gui/help"
	"github.com/marrow16/gogol/gui/icons"
	"github.com/marrow16/gogol/imaging"
	"github.com/marrow16/gogol/patterns"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	_ "image/png"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

func newFileFinder(core *Core) *fileFinder {
	result := &fileFinder{
		core:                     core,
		btnOpen:                  controls.NewButton(theme, "Open"),
		btnOpenDisabled:          controls.NewButton(theme, "Open").BackgroundColor(color.NRGBA{R: 160, G: 160, B: 160, A: 255}),
		btnCancel:                controls.NewButton(theme, "Cancel"),
		chkOnlySelectable:        controls.NewCheckBox(theme, "Only show selectable files", false),
		previewMetadataClickable: &widget.Clickable{},
		btnRefresh:               controls.NewIconButton(icons.Refresh, (theme.TextSize*5)/4),
		btnDelete:                controls.NewButton(theme, "Delete"),
		btnAddPattern:            controls.NewButton(theme, "Add Pattern"),
		btnCapturePattern:        controls.NewButton(theme, "Capture Pattern"),
		btnCopyPattern:           controls.NewButton(theme, "Copy Pattern"),
		btnShowPreview:           controls.NewButton(theme, "Show Preview"),
		btnShowRle:               controls.NewButton(theme, "Show Rle"),
		btnSearch:                controls.NewIconButton(icons.Search, (theme.TextSize*5)/4),
		btnSearchClose:           controls.NewIconButton(icons.Close, (theme.TextSize*5)/4),
	}
	result.searchInput = controls.NewInput(theme, nil, 20, nil).OnSubmit(result.searchSubmit)
	result.list = controls.NewList[*dirEntry](theme, nil, false).
		RowRenderer(result.layoutEntry).
		OnItemSelect(result.selectEntry).
		OnItemNavigate(result.navigateEntry).
		OnIsSelected(func(index int, entry *dirEntry) bool {
			return entry == result.result
		})
	result.keyCtrlFilters = []event.Filter{
		key.Filter{Name: key.NameEscape},
		key.Filter{Name: key.NameF1},
		key.Filter{Required: modKey, Name: "R"},
	}
	result.keyFilters = []event.Filter{
		key.Filter{Name: key.NameEscape},
		key.Filter{Name: key.NameF1},
		key.Filter{Name: key.NameDeleteBackward},
		key.Filter{Name: key.NameLeftArrow},
		key.Filter{Name: key.NameRightArrow},
		key.Filter{Required: modKey, Name: "R"},
		key.Filter{Required: modKey, Name: "F"},
	}
	for k := 'A'; k <= 'Z'; k++ {
		result.keyFilters = append(result.keyFilters, key.Filter{Name: key.Name(k)})
	}
	for k := '0'; k <= '9'; k++ {
		result.keyFilters = append(result.keyFilters, key.Filter{Name: key.Name(k)})
	}
	return result
}

func (f *fileFinder) show(title string, allowExts []string, allowDir bool, onSelect func(path string), onCancel func()) {
	f.allowDir = allowDir
	f.allowExts = make(map[string]struct{}, len(allowExts))
	for _, ext := range allowExts {
		f.allowExts[strings.ToLower(ext)] = struct{}{}
	}
	f.onSelect = onSelect
	f.onCancel = onCancel
	f.title = title
	f.checkCurrent = true
	f.searchClose()
	f.showing = true
	f.focus = true
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}

type fileFinder struct {
	core              *Core
	showing           bool
	focus             bool
	allowExts         map[string]struct{}
	allowDir          bool
	result            *dirEntry
	onSelect          func(path string)
	onCancel          func()
	title             string
	btnOpen           *controls.Button
	btnOpenDisabled   *controls.Button
	btnCancel         *controls.Button
	chkOnlySelectable *controls.Checkbox
	keyCtrlFilters    []event.Filter
	keyFilters        []event.Filter

	checkCurrent bool
	currentDir   *dirEntry
	backTo       *dirEntry
	list         *controls.List[*dirEntry]
	scannedDir   *dirEntry
	currentPath  []*dirEntry
	error        error

	previewMetadataShowing   bool
	previewMetadataClickable *widget.Clickable
	// searching...
	search            string
	searchShowing     bool
	searchFocus       bool
	searchActive      bool
	searchInput       *controls.Input
	btnRefresh        *controls.IconButton
	btnSearch         *controls.IconButton
	btnSearchClose    *controls.IconButton
	btnDelete         *controls.Button
	btnAddPattern     *controls.Button
	btnCapturePattern *controls.Button
	btnCopyPattern    *controls.Button
	btnShowPreview    *controls.Button
	btnShowRle        *controls.Button
}

func (f *fileFinder) selectEntry(entry *dirEntry, keyboard bool) {
	if !entry.isFile && (keyboard || f.result == entry) {
		f.result = nil
		f.currentPath = append(f.currentPath, entry)
		f.currentDir = entry
		window.Invalidate()
		return
	}
	if f.result != entry {
		window.Invalidate()
	}
	f.result = entry
}

func (f *fileFinder) navigateEntry(entry *dirEntry) {
	if f.result != entry {
		window.Invalidate()
	}
	f.result = entry
}

func (f *fileFinder) layoutEntry(gtx layout.Context, _ int, entry *dirEntry) layout.Dimensions {
	allowed := !entry.isFile || f.canSelect(entry)
	return layout.Flex{Axis: layout.Horizontal, Gap: 6}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				ht := gtx.Sp(theme.TextSize) + gtx.Dp(6)
				var img image.Image
				if !entry.isFile {
					img = icons.Folder
				} else {
					ext := strings.ToLower(filepath.Ext(entry.path))
					switch ext {
					case ".rle":
						img = icons.FileRLE
					case ".jpg", ".jpeg", ".png", ".gif":
						img = icons.FileIMG
					case ".json":
						img = icons.FileJSON
					case ".log", ".js", ".txt":
						img = icons.FileTXT
					}
				}
				if img != nil {
					r := img.Bounds()
					stack := op.Affine(
						f32.Affine2D{}.Scale(
							f32.Point{},
							f32.Point{X: float32(ht) / float32(r.Dx()), Y: float32(ht) / float32(r.Dy())},
						),
					).Push(gtx.Ops)
					paint.NewImageOp(img).Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					stack.Pop()
					if !allowed {
						defer clip.Rect{Max: image.Point{X: ht, Y: ht}}.Push(gtx.Ops).Pop()
						paint.ColorOp{Color: color.NRGBA{R: 255, G: 255, B: 255, A: 160}}.Add(gtx.Ops)
						paint.PaintOp{}.Add(gtx.Ops)
					}
				}
				return layout.Dimensions{Size: image.Point{X: ht, Y: ht}}
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(theme, theme.TextSize, entry.name)
			lbl.MaxLines = 1
			if !allowed {
				lbl.Color = color.NRGBA{R: 128, G: 128, B: 128, A: 255}
			}
			return lbl.Layout(gtx)
		}),
	)
}

func (f *fileFinder) canSelect(entry *dirEntry) bool {
	if entry == nil {
		return false
	}
	if entry.isFile {
		return f.canSelectPath(entry.path)
	}
	return f.allowDir
}

func (f *fileFinder) canSelectPath(path string) bool {
	if len(f.allowExts) > 0 {
		ext := strings.ToLower(filepath.Ext(path))
		_, ok := f.allowExts[ext]
		return ok
	}
	return true
}

func (f *fileFinder) layout(gtx layout.Context) {
	f.setCurrentDir()
	if f.focus {
		f.list.Focus(gtx)
		f.focus = false
	}
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		f.header(gtx),
		f.breadcrumbs(gtx),
		f.body(),
		f.footer(gtx),
	)
}

func (f *fileFinder) searchSubmit(s string) {
	if len(s) == 0 {
		return
	}
	f.search = strings.ToLower(s)
	f.searchActive = true
	f.scannedDir = nil
}

func (f *fileFinder) searchClose() {
	f.searchShowing = false
	if f.searchActive {
		f.scannedDir = nil
	}
	f.searchActive = false
}

func (f *fileFinder) header(gtx layout.Context) layout.FlexChild {
	if f.btnSearch.Clicked(gtx) {
		f.searchShowing = true
		f.searchInput.SetFocused(gtx)
	}
	if f.btnSearchClose.Clicked(gtx) {
		f.searchClose()
	}
	if f.searchFocus {
		f.searchFocus = false
		f.searchInput.SetFocused(gtx)
	}
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		dims := layout.Inset{Top: 8, Left: 8, Bottom: 8, Right: 8}.Layout(gtx,
			flexHorizontal(0, rigidLeftRight(0,
				func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(theme, (theme.TextSize*5)/4, f.title)
					lbl.Font.Weight = font.Bold
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				},
				func(gtx layout.Context) layout.Dimensions {
					if !f.searchShowing {
						return f.btnSearch.Layout(gtx)
					}
					return flexHorizontal(10,
						rigid(label("Search:")),
						flexed(f.searchInput.Layout),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 2}.Layout(gtx, f.btnSearchClose.Layout)
						}),
					)(gtx)
				},
			)),
		)
		borders(gtx, dims, borderColor, false, false, true, false)
		return dims
	})
}

func (f *fileFinder) refresh() {
	f.searchShowing = false
	f.searchActive = false
	f.scannedDir = nil
	f.backTo = f.result
	f.result = nil
}

func (f *fileFinder) breadcrumbs(gtx layout.Context) layout.FlexChild {
	if f.btnRefresh.Clicked(gtx) {
		f.refresh()
	}
	for i, d := range f.currentPath {
		if d.clickable.Clicked(gtx) {
			f.backTo = f.currentDir
			f.currentPath = f.currentPath[:i+1]
			f.currentDir = f.currentPath[len(f.currentPath)-1]
			f.result = nil
			window.Invalidate()
		}
	}
	items := make([]layout.FlexChild, 0, len(f.currentPath)*2)
	items = append(items,
		rigid(f.btnRefresh.Layout),
		rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(theme, theme.TextSize, "Path: ")
			lbl.Font.Weight = font.Bold
			lbl.MaxLines = 1
			return lbl.Layout(gtx)
		}))
	sep := label("/")
	last := len(f.currentPath) - 1
	for i, item := range f.currentPath {
		if i > 0 {
			items = append(items, layout.Rigid(sep))
		}
		switch {
		case i == last:
			items = append(items, rigid(label(item.name)))
		case i == 0 || item.path == "/" || item.path == "\\":
			items = append(items, rigid(linkLabel(item.clickable, "[root]")))
		default:
			items = append(items, rigid(linkLabel(item.clickable, item.name)))
		}
	}
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		dims := layout.Inset{Top: 8, Left: 8, Bottom: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Gap: 6}.Layout(gtx, items...)
		})
		borders(gtx, dims, borderColor, false, false, true, false)
		return dims
	})
}

func (f *fileFinder) body() layout.FlexChild {
	return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Gap: 8}.Layout(gtx,
			f.filesList(gtx),
			f.preview(gtx),
		)
	})
}

func (f *fileFinder) filesList(gtx layout.Context) layout.FlexChild {
	useFilters := f.keyFilters
	if f.searchInput.IsFocused(gtx) {
		useFilters = f.keyCtrlFilters
	}
	for {
		ev, ok := gtx.Event(useFilters...)
		if !ok {
			break
		}
		if kev, ok := ev.(key.Event); ok && kev.State == key.Press {
			switch kev.Name {
			case key.NameEscape:
				if f.searchShowing && f.searchInput.IsFocused(gtx) {
					f.searchClose()
				} else {
					f.showing = false
					if f.onCancel != nil {
						f.onCancel()
					}
					window.Invalidate()
				}
			case key.NameF1:
				f.core.showHelp(help.FileFinder)
			case key.NameDeleteBackward:
				if f.result != nil && f.result.isFile {
					f.deleteFile(f.result)
				}
			case key.NameLeftArrow:
				if len(f.currentPath) > 1 {
					f.backTo = f.currentDir
					f.result = nil
					f.currentPath = f.currentPath[:len(f.currentPath)-1]
					f.currentDir = f.currentPath[len(f.currentPath)-1]
					window.Invalidate()
				}
			case key.NameRightArrow:
				idx := f.list.Selected()
				if idx >= 0 && idx < len(f.list.Items) && !f.list.Items[idx].isFile {
					f.result = nil
					f.currentPath = append(f.currentPath, f.list.Items[idx])
					f.currentDir = f.list.Items[idx]
					window.Invalidate()
				}
			case "R":
				if (kev.Modifiers&key.ModCtrl == key.ModCtrl) || (kev.Modifiers&key.ModCommand == key.ModCommand) {
					f.refresh()
				} else {
					f.handleNavKeys(strings.ToUpper(string(kev.Name)))
				}
			case "F":
				if (kev.Modifiers&key.ModCtrl == key.ModCtrl) || (kev.Modifiers&key.ModCommand == key.ModCommand) {
					if !f.searchShowing {
						f.searchShowing = true
						f.searchFocus = true
						window.Invalidate()
					}
				} else {
					f.handleNavKeys(strings.ToUpper(string(kev.Name)))
				}
			default:
				f.handleNavKeys(strings.ToUpper(string(kev.Name)))
			}
		}
	}
	if f.currentDir != f.scannedDir {
		f.scannedDir = f.currentDir
		dirs := make([]*dirEntry, 0)
		files := make([]*dirEntry, 0)
		entries, _ := os.ReadDir(f.scannedDir.path)
		onlySelectable := f.chkOnlySelectable.Checked()
		for _, entry := range entries {
			name := entry.Name()
			path := filepath.Join(f.scannedDir.path, name)
			if !isHidden(name) {
				if entry.IsDir() {
					dirs = append(dirs, &dirEntry{
						parent:    f,
						path:      path,
						name:      name,
						clickable: new(widget.Clickable),
					})
				} else if (!onlySelectable || f.canSelectPath(path)) && (!f.searchActive || strings.Contains(strings.ToLower(name), f.search)) {
					files = append(files, &dirEntry{
						parent: f,
						path:   path,
						name:   name,
						isFile: true,
					})
				}
			}
		}
		slices.SortStableFunc(dirs, func(a, b *dirEntry) int {
			return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
		})
		slices.SortStableFunc(files, func(a, b *dirEntry) int {
			return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
		})
		items := append(dirs, files...)
		f.list.ResetItems(items)
		if f.backTo != nil {
			for i, e := range items {
				if e.path == f.backTo.path {
					f.result = e
					f.list.SetSelected(i)
					f.list.EnsureVisible(i)
					break
				}
			}
			f.backTo = nil
		}
		if f.result == nil && len(items) > 0 {
			f.result = items[0]
			f.list.ScrollTo(f.list.Selected())
		}
	}
	return layout.Flexed(1.5, func(gtx layout.Context) layout.Dimensions {
		dims := layout.Inset{Top: 4, Left: 4, Bottom: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return f.list.Layout(gtx)
		})
		borders(gtx, dims, borderColor, false, false, false, true)
		return dims
	})
}

func (f *fileFinder) handleNavKeys(k string) {
	idx := f.list.Selected()
	if idx >= 0 && idx < len(f.list.Items) {
		curr := f.list.Items[idx]
		if !curr.isFile {
			if strings.HasPrefix(strings.ToUpper(curr.name), k) && idx+1 < len(f.list.Items) &&
				strings.HasPrefix(strings.ToUpper(f.list.Items[idx+1].name), k) {
				idx := f.list.Selected()
				idx++
				f.list.SetSelected(idx)
				f.list.EnsureVisible(idx)
				f.navigateEntry(f.list.Items[idx])
			} else {
				for i, e := range f.list.Items {
					if strings.HasPrefix(strings.ToUpper(e.name), k) {
						f.list.SetSelected(i)
						f.list.EnsureVisible(i)
						f.navigateEntry(f.list.Items[i])
						break
					}
				}
			}
		} else if strings.HasPrefix(strings.ToUpper(curr.name), k) && idx+1 < len(f.list.Items) &&
			strings.HasPrefix(strings.ToUpper(f.list.Items[idx+1].name), k) {
			idx := f.list.Selected()
			idx++
			f.list.SetSelected(idx)
			f.list.EnsureVisible(idx)
			f.navigateEntry(f.list.Items[idx])
		} else {
			for i, e := range f.list.Items {
				if strings.HasPrefix(strings.ToUpper(e.name), k) {
					f.list.SetSelected(i)
					f.list.EnsureVisible(i)
					f.navigateEntry(f.list.Items[i])
					break
				}
			}
		}
	}
}

func (f *fileFinder) preview(gtx layout.Context) layout.FlexChild {
	if f.result != nil && f.result.previewClickable != nil && f.result.previewClicked != nil {
		if f.result.previewClickable.Clicked(gtx) {
			f.result.previewClicked(gtx)
		}
	}
	if f.result != nil {
		for _, xc := range f.result.previewExtraClickables {
			if xc.clicked(gtx) {
				xc.doClick(f.result, gtx)
			}
		}
		if f.result.previewGifFrameSlider != nil {
			if f.result.previewGifFrameSlider.Update(gtx) {
				perc := f.result.previewGifFrameSlider.Value()
				f.result.setPreviewFrame(int(perc * float32(len(f.result.previewGif.Image))))
			}
		}
	}
	if f.result != nil && f.result.isFile {
		isRle := strings.ToLower(filepath.Ext(f.result.name)) == ".rle"
		rleOk := f.result.previewRleOk
		showRle := f.result.previewRle
		if f.btnDelete.Clicked(gtx) {
			f.deleteFile(f.result)
		}
		if isRle {
			if f.btnAddPattern.Clicked(gtx) {
				f.addPattern(f.result)
			}
			if f.btnCapturePattern.Clicked(gtx) {
				f.capturePattern(f.result)
			}
			if f.btnCopyPattern.Clicked(gtx) {
				f.copyPattern(f.result, gtx)
			}
			if f.btnShowRle.Clicked(gtx) {
				f.result.previewRle = true
			}
			if f.btnShowPreview.Clicked(gtx) {
				f.result.previewRle = false
			}
		}
		return layout.Flexed(3.5, func(gtx layout.Context) layout.Dimensions {
			dims := layout.Inset{Top: 4, Left: 4, Bottom: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return flexVertical(8,
					rigid(flexHorizontal(20,
						rigid(f.btnDelete.Layout),
						conditionalRigid(isRle && rleOk, flexHorizontal(20,
							rigid(f.btnAddPattern.Layout),
							rigid(f.btnCapturePattern.Layout),
							rigid(f.btnCopyPattern.Layout),
						), nil),
						conditionalRigid(isRle, flexHorizontal(0,
							conditionalRigid(showRle, f.btnShowPreview.Layout, f.btnShowRle.Layout),
						), nil),
					)),
					rigid(f.entryPreview(f.result)),
				)(gtx)
			})
			borders(gtx, dims, borderColor, false, true, false, false)
			return dims
		})
	}
	return layout.Flexed(3.5, func(gtx layout.Context) layout.Dimensions {
		dims := layout.Inset{Top: 4, Left: 4, Bottom: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return f.entryPreview(f.result)(gtx)
		})
		borders(gtx, dims, borderColor, false, true, false, false)
		return dims
	})
}

func (f *fileFinder) deleteFile(entry *dirEntry) {
	if err := os.Remove(entry.path); err == nil {
		// remove from list and refresh...
		if idx := slices.IndexFunc(f.list.Items, func(e *dirEntry) bool {
			return e.path == entry.path
		}); idx != -1 {
			items := append(f.list.Items[:idx], f.list.Items[idx+1:]...)
			f.result = nil
			f.list.ResetItems(items)
			if idx < len(items) {
				f.list.SetSelected(idx)
				f.result = items[idx]
				f.list.EnsureVisible(idx)
			} else {
				f.result = nil
			}
			window.Invalidate()
		}
	}
}

func (f *fileFinder) addPattern(entry *dirEntry) {
	if file, err := os.Open(entry.path); err == nil {
		defer func() {
			_ = file.Close()
		}()
		if _, err = patterns.PatternRleDecoder(file); err == nil {
			f.core.settings.AddPattern(entry.path)
		}
	}
}

func (f *fileFinder) capturePattern(entry *dirEntry) {
	if file, err := os.Open(entry.path); err == nil {
		defer func() {
			_ = file.Close()
		}()
		if pattern, err := patterns.PatternRleDecoder(file); err == nil {
			pattern.Filename = entry.name
			f.core.statusBar.menuPopup.capturedPatternsPopout.addCapturedPattern(pattern, true)
		}
	}
}

func (f *fileFinder) copyPattern(entry *dirEntry, gtx layout.Context) {
	if file, err := os.Open(entry.path); err == nil {
		defer func() {
			_ = file.Close()
		}()
		if pattern, err := patterns.PatternRleDecoder(file); err == nil {
			var buf bytes.Buffer
			if err := patterns.PatternRleEncode(pattern, &buf); err == nil {
				gtx.Execute(clipboard.WriteCmd{
					Type: clipboardWriteType,
					Data: io.NopCloser(&buf),
				})
			}
		}
	}
}

func (f *fileFinder) footer(gtx layout.Context) layout.FlexChild {
	if f.btnOpen.Clicked(gtx) {
		if f.onSelect != nil && f.result != nil {
			f.onSelect(f.result.path)
		}
		f.showing = false
		window.Invalidate()
	}
	if f.btnCancel.Clicked(gtx) {
		f.showing = false
		if f.onCancel != nil {
			f.onCancel()
		}
		window.Invalidate()
	}
	if f.chkOnlySelectable.Update(gtx) {
		f.scannedDir = nil
		f.result = nil
		window.Invalidate()
	}
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		dims := layout.Inset{Top: 8, Left: 8, Bottom: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween}.Layout(gtx,
				layout.Rigid(f.chkOnlySelectable.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return flexHorizontal(20,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if f.canSelect(f.result) {
								return f.btnOpen.Layout(gtx)
							}
							return f.btnOpenDisabled.Layout(gtx)
						}),
						rigid(f.btnCancel.Layout),
					)(gtx)
				}),
			)
		})
		borders(gtx, dims, borderColor, true, false, false, false)
		return dims
	})
}

func (f *fileFinder) initialDir() (path string, info os.FileInfo, err error) {
	path, err = os.UserHomeDir()
	if err != nil {
		return
	}
	np := filepath.Join(path, "Documents")
	if i, err := os.Stat(np); err == nil && i.IsDir() {
		path = np
		np = filepath.Join(path, "GoGoL")
		if i, err = os.Stat(np); err == nil && i.IsDir() {
			path = np
		}
	}
	info, err = os.Stat(path)
	return
}

func (f *fileFinder) setCurrentDir() {
	if f.currentDir != nil && f.checkCurrent {
		if i, err := os.Stat(f.currentDir.path); err != nil || !i.IsDir() {
			f.currentDir = nil
		} else {
			f.checkCurrent = false
		}
	}
	if f.currentDir == nil {
		path, info, err := f.initialDir()
		if err != nil {
			f.error = err
			return
		}
		f.checkCurrent = false
		f.currentDir = &dirEntry{
			parent:    f,
			path:      path,
			name:      info.Name(),
			clickable: new(widget.Clickable),
		}
		f.currentPath = []*dirEntry{f.currentDir}
		for {
			parent := filepath.Dir(path)
			if parent == path {
				break
			}
			if info, f.error = os.Stat(parent); f.error != nil {
				return
			}
			f.currentPath = append(f.currentPath, &dirEntry{
				parent:    f,
				path:      parent,
				name:      info.Name(),
				clickable: new(widget.Clickable),
			})
			path = parent
		}
		slices.Reverse(f.currentPath)
	}
}

func (f *fileFinder) entryPreview(entry *dirEntry) layout.Widget {
	if entry == nil {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{}
		}
	}
	entry.mutex.Lock()
	if !entry.previewLoading && entry.preview != nil {
		entry.mutex.Unlock()
		return entry.preview
	}
	entry.previewLoading = true
	entry.mutex.Unlock()
	go func(ff *fileFinder, allowExts map[string]struct{}) {
		entry.buildPreview(ff.allowExts)
		if ff.result == entry {
			window.Invalidate()
		}
	}(f, maps.Clone(f.allowExts))
	return func(gtx layout.Context) layout.Dimensions {
		lbl := material.Label(theme, theme.TextSize, "Preview loading...")
		lbl.Font.Style = font.Italic
		lbl.Color = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
		return lbl.Layout(gtx)
	}
}

type dirEntry struct {
	parent    *fileFinder
	path      string
	name      string
	isFile    bool
	clickable *widget.Clickable

	mutex                sync.Mutex
	previewLoading       bool
	preview              layout.Widget
	previewExtra         [][2]string
	previewRle           bool
	previewRleOk         bool
	previewRleSource     string
	previewImage         image.Image
	previewError         error
	previewScrollV       *widget.List
	previewScrollH       *widget.List
	previewClickable     *widget.Clickable
	previewClicked       func(gtx layout.Context)
	previewZoom          float32
	previewMetadata      [][2]string
	prevewMetadataWidget layout.Widget
	// Gif Extras.
	previewGif             *gif.GIF
	previewGifFrame        int
	previewGifFrameSlider  *controls.Slider
	previewPlaying         bool
	previewPlay            *controls.IconButton
	previewStop            *controls.IconButton
	previewFwd             *controls.IconButton
	previewRev             *controls.IconButton
	previewExtraClickables []previewExtraClickable
	previewTimer           *time.Timer
	previewMutex           sync.Mutex
}

type previewExtraClickable struct {
	clicked func(layout.Context) bool
	doClick func(*dirEntry, layout.Context)
}

func (e *dirEntry) buildPreview(allowExts map[string]struct{}) {
	var preview layout.Widget
	var img image.Image
	var extra [][2]string
	var err error
	if !e.isFile {
		preview, img, err = e.buildPreviewDir(allowExts)
	} else {
		ext := strings.ToLower(filepath.Ext(e.path))
		switch ext {
		case ".rle":
			preview, extra, img, err = e.buildPreviewRle()
		case ".json":
			preview, extra, err = e.buildPreviewJson()
		case ".png", ".jpg", ".jpeg", ".gif":
			preview, extra, img, err = e.buildPreviewImg()
		case ".log", ".js", ".txt":
			preview, err = e.buildPreviewText()
		default:
			preview, err = e.buildPreviewCommon(false)
		}
	}
	if err != nil && preview == nil {
		preview = func(gtx layout.Context) layout.Dimensions {
			return errorLabel(err)(gtx)
		}
	}
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.preview = preview
	e.previewImage = img
	e.previewExtra = extra
	e.previewError = err
	e.previewLoading = false
}

func (e *dirEntry) buildPreviewRle() (layout.Widget, [][2]string, image.Image, error) {
	f, err := os.Open(e.path)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	data, err := io.ReadAll(f)
	if err != nil {
		extra := [][2]string{
			{"Read error:", err.Error()},
		}
		p, e2 := e.buildPreviewCommon(false)
		return p, extra, nil, e2
	}
	e.previewRleSource = string(data)
	e.previewRleOk = false
	extra := make([][2]string, 0)
	pattern, err := patterns.PatternRleDecoder(bytes.NewReader(data))
	if err != nil {
		extra = append(extra, [2]string{"RLE error:", err.Error()})
		e.previewRle = true
	} else {
		e.previewRleOk = true
		extra = append(extra,
			[2]string{"Name:", pattern.Name},
			[2]string{"Dimensions:", strconv.Itoa(pattern.Width) + " x " + strconv.Itoa(pattern.Height)})
		if pattern.Rule != nil {
			if pattern.Rule.IsCustom() {
				extra = append(extra, [2]string{"Rule", pattern.Rule.Rle()})
			} else {
				extra = append(extra, [2]string{"Rule", fmt.Sprintf("%s %q", pattern.Rule.Rle(), pattern.Rule.Name())})
			}
		}
		if pattern.Origination != "" {
			extra = append(extra, [2]string{"Origin:", pattern.Origination})
		}
		if len(pattern.Comments) > 0 {
			extra = append(extra, [2]string{"Comments:", strings.Join(pattern.Comments, "\n")})
		}
	}
	p, e2 := e.buildPreviewCommon(true)
	e.previewClickable = &widget.Clickable{}
	e.previewClicked = func(gtx layout.Context) {
		e.previewRle = !e.previewRle
	}
	if e.previewScrollV == nil {
		e.previewScrollV = &widget.List{}
		e.previewScrollV.List.Axis = layout.Vertical
		e.previewScrollH = &widget.List{}
		e.previewScrollH.List.Axis = layout.Horizontal
	}
	const minCellSize = 4
	return flexVertical(0,
		rigid(p),
		rigid(func(gtx layout.Context) layout.Dimensions {
			borders(gtx, layout.Dimensions{Size: image.Point{X: gtx.Constraints.Max.X, Y: gtx.Dp(8)}}, borderColor, false, false, true, false)
			return layout.Dimensions{Size: image.Point{Y: gtx.Dp(16)}}
		}),
		flexed(func(gtx layout.Context) layout.Dimensions {
			if e.previewRle || !e.previewRleOk {
				dims := layout.Dimensions{Size: gtx.Constraints.Max}
				borders(gtx, dims, borderColor, true, true, true, true)
				return material.Clickable(gtx, e.previewClickable, func(gtx layout.Context) layout.Dimensions {
					return material.List(theme, e.previewScrollV).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
						return e.previewScrollH.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							gtx.Constraints.Max = image.Point{X: 1 << 30, Y: 1 << 30}
							lbl := material.Label(theme, (theme.TextSize*4)/5, e.previewRleSource)
							lbl.MaxLines = 0
							if e.parent.core.monoFont != nil {
								lbl.Font = *e.parent.core.monoFont
							}
							return lbl.Layout(gtx)
						})
					})
				})
			}
			maxWd, maxHt := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
			return material.Clickable(gtx, e.previewClickable, func(gtx layout.Context) layout.Dimensions {
				var img image.Image
				if pattern.Width > maxWd || pattern.Height > maxHt {
					if e.previewImage != nil {
						img = e.previewImage
					} else {
						pImg := imaging.PatternImagePaletted(pattern, imaging.Config{
							CellSize:   1,
							Borders:    false,
							AliveColor: color.NRGBA{A: 255},
							DeadColor:  color.NRGBA{R: 255, G: 255, B: 255, A: 255},
						})
						scale := min(float32(maxWd)/float32(pattern.Width), float32(maxHt)/float32(pattern.Height))
						img = imaging.ScaleSparse(pImg, scale)
						e.previewImage = img
					}
				} else {
					cellSize := min((maxWd-1)/pattern.Width, (maxHt-1)/pattern.Height)
					borders := cellSize > minCellSize
					img = imaging.PatternImage(pattern, imaging.Config{
						CellSize:    cellSize,
						Borders:     borders,
						AliveColor:  color.NRGBA{A: 255},
						DeadColor:   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
						BorderColor: color.NRGBA{R: 128, G: 128, B: 128, A: 128},
					})
				}
				b := img.Bounds()
				iw := float32(b.Dx())
				ih := float32(b.Dy())
				maxW := float32(gtx.Constraints.Max.X)
				maxH := float32(gtx.Constraints.Max.Y)
				scale := min(maxW/iw, maxH/ih)
				w := int(iw * scale)
				h := int(ih * scale)
				stack := op.Affine(
					f32.Affine2D{}.Scale(
						f32.Point{},
						f32.Point{X: scale, Y: scale},
					),
				).Push(gtx.Ops)
				defer stack.Pop()
				paint.NewImageOp(img).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				return layout.Dimensions{
					Size: image.Point{X: w, Y: h},
				}
			})

		}),
	), extra, nil, e2
}

func (e *dirEntry) buildPreviewImg() (layout.Widget, [][2]string, image.Image, error) {
	p, err := e.buildPreviewCommon(false)
	if err != nil {
		return nil, nil, nil, err
	}
	f, err := os.Open(e.path)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	extras := make([][2]string, 0)
	var img image.Image
	gifAnimated := false
	switch strings.ToLower(filepath.Ext(e.name)) {
	case ".png":
		var header [26]byte
		if _, err = io.ReadFull(f, header[:]); err == nil {
			bitDepth := header[24]
			colorType := header[25]
			if _, err = f.Seek(0, io.SeekStart); err == nil {
				if img, err = png.Decode(f); err == nil {
					extras = append(extras, [2]string{"Dimensions:", strconv.Itoa(img.Bounds().Dx()) + " x " + strconv.Itoa(img.Bounds().Dy()) + " (" + pngColorDepth(bitDepth, colorType) + ")"})
					if _, err := f.Seek(0, io.SeekStart); err == nil {
						e.previewMetadata, _ = imaging.PngMetadata(f)
					}
				}
			}
		}
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(f)
	case ".gif":
		var g *gif.GIF
		if g, err = gif.DecodeAll(f); err == nil {
			if gifAnimated = len(g.Image) > 1; gifAnimated {
				e.previewGif = g
				e.previewPlay = controls.NewIconButton(icons.Play, (theme.TextSize/2)*3)
				e.previewStop = controls.NewIconButton(icons.Stop, (theme.TextSize/2)*3)
				e.previewFwd = controls.NewIconButton(icons.SkipForward, (theme.TextSize/2)*3)
				e.previewRev = controls.NewIconButton(icons.SkipBackward, (theme.TextSize/2)*3)
				e.previewGifFrameSlider = controls.NewSlider(theme, layout.Horizontal, 0).Square().Focusable(false)
				e.previewGifFrameSlider.LockSteps(len(g.Image) - 1)
				e.previewExtraClickables = []previewExtraClickable{
					{e.previewPlay.Clicked, func(e *dirEntry, gtx layout.Context) {
						e.playPreview()
					}},
					{e.previewStop.Clicked, func(e *dirEntry, gtx layout.Context) {
						e.stopPreview()
					}},
					{e.previewFwd.Clicked, func(e *dirEntry, gtx layout.Context) {
						e.nextPreviewFrame()
					}},
					{e.previewRev.Clicked, func(e *dirEntry, gtx layout.Context) {
						e.previousPreviewFrame()
					}},
				}
			}
			img = g.Image[0]
			if gifAnimated {
				extras = append(extras,
					[2]string{"Dimensions:", strconv.Itoa(img.Bounds().Dx()) + " x " + strconv.Itoa(img.Bounds().Dy()) + " (" + strconv.Itoa(len(g.Image)) + " frames)"})
			}
		}
	}
	if err != nil {
		extras = append(extras, [2]string{"PNG error:", err.Error()})
		return p, extras, nil, nil
	}
	e.previewClickable = &widget.Clickable{}
	e.previewClicked = func(gtx layout.Context) {
		e.previewZoom *= 1.25
		window.Invalidate()
	}
	e.previewZoom = 1.0
	return flexVertical(0,
		rigid(p),
		conditionalRigid(gifAnimated, func(gtx layout.Context) layout.Dimensions {
			dpw := unit.Dp(float32(measureMaxText(gtx, font.Bold, "Dimensions:"))/gtx.Metric.PxPerDp) + 16
			return inset(0, 0, dpw, 0, flexHorizontal(10,
				rigid(e.previewRev.Layout),
				conditionalRigid(e.previewPlaying, e.previewStop.Layout, e.previewPlay.Layout),
				rigid(e.previewFwd.Layout),
				rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					ht := gtx.Sp((theme.TextSize / 3) * 5)
					gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = ht, ht
					markers := len(e.previewGif.Image) - 1
					if gtx.Constraints.Max.X/markers < 8 {
						markers = 0
					}
					e.previewGifFrameSlider.Markers(markers, 0)
					return verticalCenter(e.previewGifFrameSlider.Layout)(gtx)
				}),
			))(gtx)
		}, nil),
		rigid(func(gtx layout.Context) layout.Dimensions {
			borders(gtx, layout.Dimensions{Size: image.Point{X: gtx.Constraints.Max.X, Y: gtx.Dp(8)}}, borderColor, false, false, true, false)
			return layout.Dimensions{Size: image.Point{Y: gtx.Dp(16)}}
		}),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return material.Clickable(gtx, e.previewClickable, func(gtx layout.Context) layout.Dimensions {
				img := e.previewImage
				if img == nil {
					return layout.Dimensions{}
				}
				b := img.Bounds()
				if b.Dx() > gtx.Constraints.Max.X || b.Dy() > gtx.Constraints.Max.Y {
					iw := float32(b.Dx())
					ih := float32(b.Dy())
					maxW := float32(gtx.Constraints.Max.X)
					maxH := float32(gtx.Constraints.Max.Y)
					scale := min(maxW/iw, maxH/ih)
					w := int(iw * scale)
					h := int(ih * scale)
					stack := op.Affine(
						f32.Affine2D{}.Scale(
							f32.Point{},
							f32.Point{X: scale, Y: scale},
						),
					).Push(gtx.Ops)
					defer stack.Pop()
					paint.NewImageOp(img).Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					return layout.Dimensions{
						Size: image.Point{X: w, Y: h},
					}
				} else if e.previewZoom > 1.0 {
					iw := float32(b.Dx())
					ih := float32(b.Dy())
					maxW := float32(gtx.Constraints.Max.X)
					maxH := float32(gtx.Constraints.Max.Y)
					fitScale := min(float32(1), min(maxW/iw, maxH/ih))
					scale := fitScale * e.previewZoom
					w := int(iw * scale)
					h := int(ih * scale)
					if w > gtx.Constraints.Max.X || h > gtx.Constraints.Max.Y {
						e.previewZoom = 1.0
					} else {
						stack := op.Affine(
							f32.Affine2D{}.Scale(
								f32.Point{},
								f32.Point{X: scale, Y: scale},
							),
						).Push(gtx.Ops)
						defer stack.Pop()
						paint.NewImageOp(img).Add(gtx.Ops)
						paint.PaintOp{}.Add(gtx.Ops)
						return layout.Dimensions{
							Size: image.Point{X: w, Y: h},
						}
					}
				}
				size := img.Bounds().Size()
				stack := clip.Rect{Max: size}.Push(gtx.Ops)
				defer stack.Pop()
				paint.NewImageOp(img).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				return layout.Dimensions{Size: size}
			})
		}),
	), extras, img, nil
}

func pngColorDepth(bitDepth, colorType byte) string {
	switch colorType {
	case 0: // Grayscale
		return fmt.Sprintf("%d-bit grayscale", bitDepth)
	case 2: // Truecolor
		return fmt.Sprintf("%d-bit color", bitDepth*3)
	case 3: // Indexed color
		return fmt.Sprintf("%d-bit indexed color", bitDepth)
	case 4: // Grayscale + alpha
		return fmt.Sprintf("%d-bit grayscale + alpha", bitDepth*2)
	case 6: // Truecolor + alpha
		return fmt.Sprintf("%d-bit color + alpha", bitDepth*4)
	default:
		return "unknown"
	}
}

func (e *dirEntry) buildPreviewJson() (layout.Widget, [][2]string, error) {
	f, err := os.Open(e.path)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	var js any
	if err := json.NewDecoder(f).Decode(&js); err != nil {
		extra := [][2]string{{"JSON error:", err.Error()}}
		p, e2 := e.buildPreviewCommon(false)
		return p, extra, e2
	}
	p, err := e.buildPreviewCommon(false)
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	_ = enc.Encode(js)
	jtxt := string(buf.Bytes())
	if e.previewScrollV == nil {
		e.previewScrollV = &widget.List{}
		e.previewScrollV.List.Axis = layout.Vertical
		e.previewScrollH = &widget.List{}
		e.previewScrollH.List.Axis = layout.Horizontal
	}
	return flexVertical(0,
		rigid(p),
		rigid(func(gtx layout.Context) layout.Dimensions {
			borders(gtx, layout.Dimensions{Size: image.Point{X: gtx.Constraints.Max.X, Y: gtx.Dp(8)}}, borderColor, false, false, true, false)
			return layout.Dimensions{Size: image.Point{Y: gtx.Dp(16)}}
		}),
		flexed(func(gtx layout.Context) layout.Dimensions {
			dims := layout.Dimensions{Size: gtx.Constraints.Max}
			borders(gtx, dims, borderColor, true, true, true, true)
			return material.List(theme, e.previewScrollV).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return material.List(theme, e.previewScrollH).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					gtx.Constraints.Max = image.Point{X: 1 << 30, Y: 1 << 30}
					lbl := material.Label(theme, (theme.TextSize*4)/5, jtxt)
					lbl.MaxLines = 0
					if e.parent.core.monoFont != nil {
						lbl.Font = *e.parent.core.monoFont
					}
					return lbl.Layout(gtx)
				})
			})
		}),
	), nil, nil
}

func (e *dirEntry) buildPreviewText() (layout.Widget, error) {
	f, err := os.Open(e.path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	p, err := e.buildPreviewCommon(false)
	if err != nil {
		return nil, err
	}
	data, _ := io.ReadAll(f)
	txt := strings.ReplaceAll(string(data), "\t", "  ")
	if e.previewScrollV == nil {
		e.previewScrollV = &widget.List{}
		e.previewScrollV.List.Axis = layout.Vertical
		e.previewScrollH = &widget.List{}
		e.previewScrollH.List.Axis = layout.Horizontal
	}
	return flexVertical(0,
		rigid(p),
		rigid(func(gtx layout.Context) layout.Dimensions {
			borders(gtx, layout.Dimensions{Size: image.Point{X: gtx.Constraints.Max.X, Y: gtx.Dp(8)}}, borderColor, false, false, true, false)
			return layout.Dimensions{Size: image.Point{Y: gtx.Dp(16)}}
		}),
		flexed(func(gtx layout.Context) layout.Dimensions {
			dims := layout.Dimensions{Size: gtx.Constraints.Max}
			borders(gtx, dims, borderColor, true, true, true, true)
			return material.List(theme, e.previewScrollV).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return e.previewScrollH.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					gtx.Constraints.Max = image.Point{X: 1 << 30, Y: 1 << 30}
					lbl := material.Label(theme, (theme.TextSize*4)/5, txt)
					lbl.MaxLines = 0
					if e.parent.core.monoFont != nil {
						lbl.Font = *e.parent.core.monoFont
					}
					return lbl.Layout(gtx)
				})
			})
		}),
	), nil
}

func (e *dirEntry) buildPreviewCommon(isRle bool) (layout.Widget, error) {
	stat, err := os.Stat(e.path)
	if err != nil {
		return nil, err
	}
	modifiedLabel := stat.ModTime().Format("2006-01-02 15:04:05")
	sizeLabel := fileSize(stat.Size())
	return flexVertical(8,
		rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(theme, (theme.TextSize*5)/4, e.name)
			lbl.Font.Weight = font.Bold
			return lbl.Layout(gtx)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			labelMax := measureMaxText(gtx, font.Bold, "Modified: ", "Size:: ", "Dimensions: ")
			rows := []layout.FlexChild{
				rigid(flexHorizontal(20,
					rigidLabel("Size:", text.End, font.Bold, labelMax),
					rigid(label(sizeLabel)),
				)),
				rigid(flexHorizontal(20,
					rigidLabel("Modified:", text.End, font.Bold, labelMax),
					rigid(label(modifiedLabel)),
				)),
			}
			if e.previewImage != nil && len(e.previewExtra) == 0 {
				dims := e.previewImage.Bounds()
				rows = append(rows,
					rigid(flexHorizontal(20,
						rigidLabel("Dimensions:", text.End, font.Bold, labelMax),
						rigid(label(strconv.Itoa(dims.Max.X)+" x "+strconv.Itoa(dims.Max.Y))),
					)),
				)
			}
			if len(e.previewExtra) > 0 {
				extraRows := make([]layout.FlexChild, 0, len(e.previewExtra))
				for _, x := range e.previewExtra {
					extra := x
					extraRows = append(extraRows, rigid(flexHorizontal(20,
						rigidLabel(extra[0], text.End, font.Bold, labelMax),
						rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(theme, theme.TextSize, extra[1])
							lbl.MaxLines = 6
							return lbl.Layout(gtx)
						}),
					)))
				}
				rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
					if e.previewRle {
						return layout.Dimensions{}
					}
					return flexVertical(4, extraRows...)(gtx)
				}))
			}
			rows = append(rows, e.buildPreviewMetadata())
			return flexVertical(4, rows...)(gtx)
		}),
	), nil
}

func (e *dirEntry) buildPreviewMetadata() layout.FlexChild {
	return rigid(func(gtx layout.Context) layout.Dimensions {
		hasMetadata := len(e.previewMetadata) > 0
		if !hasMetadata {
			return layout.Dimensions{}
		}
		if e.parent.previewMetadataClickable.Clicked(gtx) {
			e.parent.previewMetadataShowing = !e.parent.previewMetadataShowing
			window.Invalidate()
		}
		return flexVertical(8,
			conditionalRigid(e.parent.previewMetadataShowing,
				linkLabel(e.parent.previewMetadataClickable, "Show less"),
				linkLabel(e.parent.previewMetadataClickable, "Show more"),
			),
			conditionalRigid(e.parent.previewMetadataShowing, e.buildPreviewMetadataRows(), nil),
		)(gtx)
	})
}

func (e *dirEntry) buildPreviewMetadataRows() layout.Widget {
	if e.prevewMetadataWidget == nil {
		e.prevewMetadataWidget = func(gtx layout.Context) layout.Dimensions {
			labels := make([]string, 0, len(e.previewMetadata))
			for _, m := range e.previewMetadata {
				labels = append(labels, m[0]+": ")
			}
			labelMax := measureMaxText(gtx, font.Bold, labels...)
			rows := make([]layout.FlexChild, 0, len(e.previewMetadata))
			for _, m := range e.previewMetadata {
				rows = append(rows, rigid(flexHorizontal(20,
					rigidLabel(m[0]+":", text.End, font.Bold, labelMax),
					rigid(label(m[1])),
				)))
			}
			return flexVertical(4, rows...)(gtx)
		}
	}
	return e.prevewMetadataWidget
}

func (e *dirEntry) buildPreviewDir(allowExts map[string]struct{}) (layout.Widget, image.Image, error) {
	stat, err := os.Stat(e.path)
	if err != nil {
		return nil, nil, err
	} else if !stat.IsDir() {
		return nil, nil, fmt.Errorf("%q is not a directory", e.path)
	}
	modifiedLabel := stat.ModTime().Format("2006-01-02 15:04:05")
	files := 0
	selectable := 0
	subDirs := 0
	entries, err := os.ReadDir(e.path)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !isHidden(name) {
			if entry.IsDir() {
				subDirs++
			} else {
				files++
				if len(allowExts) > 0 {
					ext := filepath.Ext(name)
					if _, ok := allowExts[ext]; ok {
						selectable++
					}
				} else {
					selectable++
				}
			}
		}
	}
	filesLabel := strconv.Itoa(files)
	if len(allowExts) > 0 {
		filesLabel += " (" + strconv.Itoa(selectable) + " selectable)"
	}
	dirsLabel := strconv.Itoa(subDirs)
	preview := flexVertical(8,
		rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(theme, (theme.TextSize*5)/4, e.name)
			lbl.Font.Weight = font.Bold
			return lbl.Layout(gtx)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			labelMax := measureMaxText(gtx, font.Bold, "Files: ", "Modified: ", "Sub-dirs: ")
			return flexVertical(4,
				rigid(flexHorizontal(20,
					rigidLabel("Modified:", text.End, font.Bold, labelMax),
					rigid(label(modifiedLabel)),
				)),
				rigid(flexHorizontal(20,
					rigidLabel("Files:", text.End, font.Bold, labelMax),
					rigid(label(filesLabel)),
				)),
				rigid(flexHorizontal(20,
					rigidLabel("Sub-dirs:", text.End, font.Bold, labelMax),
					rigid(label(dirsLabel)),
				)),
			)(gtx)
		}),
	)
	return preview, nil, nil
}

func (e *dirEntry) playPreview() {
	e.previewMutex.Lock()
	if e.previewPlaying {
		e.previewMutex.Unlock()
		return
	}
	e.previewPlaying = true
	if e.previewGif.LoopCount == -1 {
		e.previewGifFrame = 0
	}
	e.previewGifFrameSlider.SetValue(float32(e.previewGifFrame) / float32(max(len(e.previewGif.Image)-1, 1)))
	e.previewMutex.Unlock()
	e.schedulePreviewFrame()
}

func (e *dirEntry) schedulePreviewFrame() {
	e.previewMutex.Lock()
	if !e.previewPlaying {
		e.previewMutex.Unlock()
		return
	}
	delay := max(e.previewGif.Delay[e.previewGifFrame], 1)
	e.previewTimer = time.AfterFunc(time.Duration(delay)*10*time.Millisecond, func() {
		e.previewMutex.Lock()
		if !e.previewPlaying {
			e.previewMutex.Unlock()
			return
		}
		e.previewGifFrame = (e.previewGifFrame + 1) % len(e.previewGif.Image)
		e.previewGifFrameSlider.SetValue(float32(e.previewGifFrame) / float32(max(len(e.previewGif.Image)-1, 1)))
		e.previewImage = e.previewGif.Image[e.previewGifFrame]
		e.previewMutex.Unlock()
		window.Invalidate()
		if e.previewGif.LoopCount == -1 && e.previewGifFrame == len(e.previewGif.Image)-1 {
			e.previewPlaying = false
			return
		}
		e.schedulePreviewFrame()
	})
	e.previewMutex.Unlock()
}

func (e *dirEntry) stopPreview() {
	e.previewMutex.Lock()
	defer e.previewMutex.Unlock()
	e.previewPlaying = false
	if e.previewTimer != nil {
		e.previewTimer.Stop()
	}
}

func (e *dirEntry) setPreviewFrame(f int) {
	e.previewMutex.Lock()
	defer e.previewMutex.Unlock()
	e.previewPlaying = false
	if e.previewTimer != nil {
		e.previewTimer.Stop()
	}
	e.previewGifFrame = max(0, min(f, len(e.previewGif.Image)-1))
	e.previewImage = e.previewGif.Image[e.previewGifFrame]
}

func (e *dirEntry) nextPreviewFrame() {
	e.previewMutex.Lock()
	defer e.previewMutex.Unlock()
	e.previewPlaying = false
	if e.previewTimer != nil {
		e.previewTimer.Stop()
	}
	frames := len(e.previewGif.Image)
	e.previewGifFrame = (e.previewGifFrame + 1) % frames
	e.previewGifFrameSlider.SetValue(float32(e.previewGifFrame) / float32(max(frames-1, 1)))
	e.previewImage = e.previewGif.Image[e.previewGifFrame]
}

func (e *dirEntry) previousPreviewFrame() {
	e.previewMutex.Lock()
	defer e.previewMutex.Unlock()
	e.previewPlaying = false
	if e.previewTimer != nil {
		e.previewTimer.Stop()
	}
	if e.previewGifFrame > 0 {
		e.previewGifFrame--
	} else {
		e.previewGifFrame = len(e.previewGif.Image) - 1
	}
	e.previewGifFrameSlider.SetValue(float32(e.previewGifFrame) / float32(max(len(e.previewGif.Image)-1, 1)))
	e.previewImage = e.previewGif.Image[e.previewGifFrame]
}

func fileSize(size int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case size >= GB:
		return strconv.FormatFloat(float64(size)/GB, 'f', 1, 64) + " GB"
	case size >= MB:
		return strconv.FormatFloat(float64(size)/MB, 'f', 1, 64) + " MB"
	case size >= KB:
		return strconv.FormatFloat(float64(size)/KB, 'f', 1, 64) + " KB"
	default:
		return strconv.Itoa(int(size)) + " bytes"
	}
}
