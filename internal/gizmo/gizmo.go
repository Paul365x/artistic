//
// the name widget was taken and means something specific in fyne
// these are little reusable artifacts for the gui
//

package gizmo

import (
	"errors"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"path/filepath"
	"slices"
	"strings"

	"golang.design/x/clipboard"

	"github.com/artistic/internal/state"
)

// gizmo_title returns a container surrounding text that has been styled as a heading/title
func Title(s string) *fyne.Container {
	color := theme.ForegroundColor()
	txt := canvas.NewText(s, color)
	//txt.TextSize = theme.TextHeadingSize()
	// could simply bold them instead
	txt.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewBorder(
		txt,
		nil, nil, nil, nil,
	)
} // gizmo_title()

// Pick_box creates a selectable, addable, deletable list of items
func Pick_box(s []string, placeholder string) *fyne.Container {

	sel_id := -1 // index of selected list item - -1 is no selection

	// setup the widgets and their bindings
	pick_shadow := binding.BindStringList(&s)
	selector := widget.NewEntry()
	selector.SetPlaceHolder(placeholder)

	list := widget.NewListWithData(
		pick_shadow,
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(i binding.DataItem, o fyne.CanvasObject) {
			o.(*widget.Label).Bind(i.(binding.String))
		},
	)
	list.OnSelected = func(id int) {
		sel_id = id
		selector.Text = s[id]
		selector.Refresh()
	}

	add_button := widget.NewButtonWithIcon("",theme.ContentAddIcon(), func() {
		pick_shadow.Append(selector.Text)
	})
	del_button := widget.NewButtonWithIcon("",theme.ContentRemoveIcon(), func() {
		if sel_id >= 0 {
			s = slices.Delete(s, sel_id, sel_id+1)
			sel_id = -1
			selector.SetText("")
			selector.Refresh()
			pick_shadow.Reload()
			list.UnselectAll()
			list.Refresh()
		}
	})

	// setup the layouts
	buttons := container.NewHBox(
		add_button,
		del_button,
	)
	select_bar := container.NewBorder(
		nil, nil,
		buttons,
		nil,
		selector,
	)

	return container.NewBorder(
		select_bar,
		nil, nil, nil,
		list,
	)
}

// SliceIndex finds something in a slice
func SliceIndex(limit int, predicate func(i int) bool) int {
	for i := 0; i < limit; i++ {
		if predicate(i) {
			return i
		}
	}
	return -1
}

// Pick_Radio creates a selectable, addable, deletable radio_group of items
type PickRadio struct {
	Sign *fyne.Container
	Window fyne.Window
	Rg *widget.RadioGroup
	S []string
	Root string
	Cwd *string
	Plc string
	Notify func(string, string, *fyne.Container) *fyne.Container
	Change func(string)
	Add func(string) bool
	Del func(string) bool
}

func AddTrailingSlash(path string) string {
	// Clean the path first to fix structural errors (optional)
	cleaned := filepath.Clean(path)
	
	// Check if it already has the correct OS trailing separator
	if !strings.HasSuffix(cleaned, string(os.PathSeparator)) {
		return cleaned + string(os.PathSeparator)
	}
	return cleaned
}

type PathType string

const (
	PathEmpty   PathType = "empty"
	PathFull    PathType = "full"
	PathBase    PathType = "base"
	PathPartial PathType = "partial"
)

func classifyPath(p string) PathType {
	if p == "" {
		return PathEmpty
	}

	// 1. Check if it's a full/absolute path
	if filepath.IsAbs(p) {
		return PathFull
	}

	// Clean the path to normalize trailing slashes (e.g., "folder/" -> "folder")
	// Note: If you want "folder/" to count as partial rather than base, omit filepath.Clean.
	cleaned := filepath.Clean(p)

	// 2. Check if it's just a base name (no directory separators)
	if filepath.Dir(cleaned) == "." && cleaned != "." && cleaned != ".." {
		return PathBase
	}

	// 3. Otherwise, it's a partial/relative path
	return PathPartial
}

func (p *PickRadio) Create () *fyne.Container {

	// setup the widgets and their bindings
	pick_shadow := binding.BindStringList(&p.S)
	selector := widget.NewEntry()
	selector.SetPlaceHolder(p.Plc)

	p.Rg = widget.NewRadioGroup(p.S, nil)
	p.Rg.OnChanged = func(s string) {
		base := filepath.Base(s)
		s = filepath.Join(state.CWD, base)
		selector.SetText(s)
		selector.Refresh()
		p.Change(s)
	}

	// add and delete also need to change the instances slice
	add_button := widget.NewButtonWithIcon("",theme.ContentAddIcon(), func() {
		dispText := selector.Text
		if !p.Add(selector.Text) {
			return
		}		
		
		p.Rg.Append(dispText)
		p.Rg.SetSelected(dispText)
		p.S = append(p.S, selector.Text)
	})

	del_button := widget.NewButtonWithIcon("",theme.ContentRemoveIcon(), func() {
		//if !
		p.Del(selector.Text) /*{
			sel_id := SliceIndex(len(p.S), func(i int) bool { return p.S[i] == selector.Text })
    	 	p.S = slices.Delete(p.S, sel_id, sel_id+1)
			p.Rg.Options = slices.Delete(p.Rg.Options, sel_id, sel_id+1)
			return
		}*/
		sel_id := SliceIndex(len(p.S), func(i int) bool { return p.S[i] == selector.Text })
		p.S = slices.Delete(p.S, sel_id, sel_id+1)
		p.Rg.Options = slices.Delete(p.Rg.Options, sel_id, sel_id+1)
		selector.SetText("")
		selector.Refresh()
		pick_shadow.Reload()
		p.Rg.Selected = ""
		p.Rg.Refresh()
	})

	copy_button := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() {
		str := strings.Join(p.S, ",")
		clipboard.Write(clipboard.FmtText, []byte(str))
		p.Notify(string("Copied files"), "aok", p.Sign)
	})

	file_button := widget.NewButtonWithIcon("", theme.FileIcon(), func() {
		d := dialog.NewFileOpen(func(uc fyne.URIReadCloser, err error) {
		    if uc != nil {
				filePath := filepath.Clean(uc.URI().Path())				
				dirPath := filepath.Clean(filepath.Dir(filePath))
				cwd := filepath.Clean(*p.Cwd)
				rt := filepath.Clean(p.Root)				
				if cwd != rt && dirPath != cwd {
					err = errors.ErrUnsupported
					p.Notify(string("Different directory to the other files"),
					"error",
					p.Sign)
					return
				}
				file,_ := filepath.Rel(p.Root, filePath)
		    	selector.SetText(file)	
				selector.Refresh()	
		    }
	    },	p.Window)
	    pathURI := storage.NewFileURI(*p.Cwd)
	    listURI, _ := storage.ListerForURI(pathURI)
	    d.SetLocation(listURI)
		d.Show()
	})

	// setup the layouts
	buttons := container.NewHBox(
		add_button,
		del_button,
		copy_button,
		file_button,
	)
	select_bar := container.NewBorder(
		nil, nil,
		buttons,
		nil,
		selector,
	)

	return container.NewBorder(
		select_bar,
		nil, nil, nil,
		p.Rg,
	)
}

// Labeled_input creates and entry widget with label and data binding
func Labeled_input(shadow_var *string, plc_holder string, display string) (binding.ExternalString, *fyne.Container) {
	shadow := binding.BindString(shadow_var)
	input := widget.NewEntryWithData(shadow)
	input.SetPlaceHolder(plc_holder)
	return shadow, container.NewBorder(
		nil,
		nil,
		widget.NewLabel(display),
		nil,
		input,
	)

} // Labeled_input
