package yui

import "github.com/egoist/mygo/ui"

// CodeEditorScrollY returns the current vertical scroll offset of ce for tests.
func CodeEditorScrollY(ce *CodeEditorEl) float64 {
	if ce == nil || ce.st == nil {
		return 0
	}
	return ui.Untrack(func() float64 {
		return ce.st.ScrollY()
	})
}
