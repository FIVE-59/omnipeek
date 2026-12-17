package appcore

import (
	"runtime"
	"strings"
	"sync"
	"time"

	"OmniPeek/internal/logx"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

type comRequest struct {
	kind string // selection | folder | hover
	fg   uintptr
	resp chan string
}

var (
	comOnce sync.Once
	comCh   = make(chan comRequest, 16)
)

func startComService() {
	comOnce.Do(func() {
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
				logx.Warnf("selection", "CoInitializeEx: %v", err)
				return
			}
			defer ole.CoUninitialize()
			for req := range comCh {
				switch req.kind {
				case "selection":
					req.resp <- currentSelection(req.fg)
				case "selections":
					req.resp <- currentSelections(req.fg)
				case "folder":
					req.resp <- currentFolder(req.fg)
				case "hover":
					req.resp <- currentHover(req.fg)
				}
			}
		}()
	})
}

func comCall(kind string, fg uintptr) string {
	startComService()
	resp := make(chan string, 1)
	select {
	case comCh <- comRequest{kind: kind, fg: fg, resp: resp}:
	case <-time.After(20 * time.Millisecond):
		return ""
	}
	select {
	case p := <-resp:
		return p
	case <-time.After(150 * time.Millisecond):
		return ""
	}
}

func getHovered(fg uintptr) string { return comCall("hover", fg) }

func getSelections(fg uintptr) []string {
	raw := comCall("selections", fg)
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func shellWindowsFor(fg uintptr) (*ole.IDispatch, *ole.IDispatch, bool) {
	shellUnknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return nil, nil, false
	}
	shell, err := shellUnknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		shellUnknown.Release()
		return nil, nil, false
	}
	winsVar, err := oleutil.CallMethod(shell, "Windows")
	if err != nil {
		shell.Release()
		return nil, nil, false
	}
	wins := winsVar.ToIDispatch()
	if wins == nil {
		shell.Release()
		return nil, nil, false
	}

	count := propInt(wins, "Count")
	for i := 0; i < count; i++ {
		itemVar, err := oleutil.CallMethod(wins, "Item", i)
		if err != nil {
			continue
		}
		item := itemVar.ToIDispatch()
		if item == nil {
			continue
		}
		hwnd := uintptr(propInt(item, "HWND"))
		if hwnd != 0 && (sameRoot(hwnd, fg) || hwnd == fg) {
			return shell, item, true
		}
		item.Release()
	}
	wins.Release()
	shell.Release()
	return nil, nil, false
}

func currentFolder(fg uintptr) (result string) {
	defer func() {
		if r := recover(); r != nil {
			result = ""
		}
	}()
	shell, item, ok := shellWindowsFor(fg)
	if !ok {
		return ""
	}
	defer shell.Release()
	defer item.Release()

	docVar, err := oleutil.GetProperty(item, "Document")
	if err != nil {
		return ""
	}
	doc := docVar.ToIDispatch()
	if doc == nil {
		return ""
	}
	defer doc.Release()

	folderVar, err := oleutil.GetProperty(doc, "Folder")
	if err != nil {
		return ""
	}
	folder := folderVar.ToIDispatch()
	if folder == nil {
		return ""
	}
	defer folder.Release()

	selfVar, err := oleutil.GetProperty(folder, "Self")
	if err != nil {
		return ""
	}
	self := selfVar.ToIDispatch()
	if self == nil {
		return ""
	}
	defer self.Release()
	return propString(self, "Path")
}

func currentSelection(fg uintptr) (result string) {
	defer func() {
		if r := recover(); r != nil {
			logx.Warnf("selection", "currentSelection panic: %v", r)
			result = ""
		}
	}()

	shell, item, ok := shellWindowsFor(fg)
	if !ok {
		return ""
	}
	defer shell.Release()
	defer item.Release()
	return selectionFromItem(item)
}

func currentSelections(fg uintptr) (result string) {
	defer func() {
		if r := recover(); r != nil {
			logx.Warnf("selection", "currentSelections panic: %v", r)
			result = ""
		}
	}()
	shell, item, ok := shellWindowsFor(fg)
	if !ok {
		return ""
	}
	defer shell.Release()
	defer item.Release()
	return allSelectionsFromItem(item)
}

func allSelectionsFromItem(item *ole.IDispatch) string {
	docVar, err := oleutil.GetProperty(item, "Document")
	if err != nil {
		return ""
	}
	doc := docVar.ToIDispatch()
	if doc == nil {
		return ""
	}
	defer doc.Release()

	var paths []string
	if selVar, err := oleutil.GetProperty(doc, "SelectedItems"); err == nil {
		if sel := selVar.ToIDispatch(); sel != nil {
			n := propInt(sel, "Count")
			for i := 0; i < n; i++ {
				if p := itemPathAt(sel, i); p != "" {
					paths = append(paths, p)
				}
			}
			sel.Release()
		}
	}
	if len(paths) == 0 {
		if focVar, err := oleutil.GetProperty(doc, "FocusedItem"); err == nil {
			if foc := focVar.ToIDispatch(); foc != nil {
				if p := propString(foc, "Path"); p != "" {
					paths = append(paths, p)
				}
				foc.Release()
			}
		}
	}
	return strings.Join(paths, "\n")
}

func selectionFromItem(item *ole.IDispatch) string {
	docVar, err := oleutil.GetProperty(item, "Document")
	if err != nil {
		return ""
	}
	doc := docVar.ToIDispatch()
	if doc == nil {
		return ""
	}
	defer doc.Release()

	if selVar, err := oleutil.GetProperty(doc, "SelectedItems"); err == nil {
		sel := selVar.ToIDispatch()
		if sel != nil {
			n := propInt(sel, "Count")
			if n > 0 {
				if p := itemPathAt(sel, 0); p != "" {
					sel.Release()
					return p
				}
			}
			sel.Release()
		}
	}

	if focVar, err := oleutil.GetProperty(doc, "FocusedItem"); err == nil {
		if foc := focVar.ToIDispatch(); foc != nil {
			defer foc.Release()
			return propString(foc, "Path")
		}
	}
	return ""
}

func itemPathAt(coll *ole.IDispatch, i int) string {
	v, err := oleutil.CallMethod(coll, "Item", i)
	if err != nil {
		return ""
	}
	it := v.ToIDispatch()
	if it == nil {
		return ""
	}
	defer it.Release()
	return propString(it, "Path")
}

func propInt(disp *ole.IDispatch, name string) int {
	v, err := oleutil.GetProperty(disp, name)
	if err != nil || v == nil {
		return 0
	}
	switch x := v.Value().(type) {
	case int32:
		return int(x)
	case int64:
		return int(x)
	case uint64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

func propString(disp *ole.IDispatch, name string) string {
	v, err := oleutil.GetProperty(disp, name)
	if err != nil || v == nil {
		return ""
	}
	return v.ToString()
}
