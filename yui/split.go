package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitEl is a fluent-builder wrapper around MyGo's horizontal and vertical
// resizable split panes (supporting pointer drag, arrow keys, and double-click reset).
type SplitEl struct {
	sp *ui.SplitElement
}

// Split lays out first and second side by side, storing the primary pane's DIP
// width in size.
func Split(size *ui.Signal[float32], first, second func()) *SplitEl {
	return &SplitEl{sp: ui.Split(size, first, second)}
}

// SplitVertical lays out first above second, storing the primary pane's DIP
// height in size.
func SplitVertical(size *ui.Signal[float32], first, second func()) *SplitEl {
	return &SplitEl{sp: ui.SplitVertical(size, first, second)}
}

// SplitPercent lays out first and second side by side by percentage (0..100).
func SplitPercent(pct *ui.Signal[float32], first, second func()) *SplitEl {
	return &SplitEl{sp: ui.SplitPercent(pct, first, second)}
}

// SplitVerticalPercent lays out first above second by percentage (0..100).
func SplitVerticalPercent(pct *ui.Signal[float32], first, second func()) *SplitEl {
	return &SplitEl{sp: ui.SplitVerticalPercent(pct, first, second)}
}

// Limits constrains the primary pane's minimum and maximum size in DIPs.
func (sp *SplitEl) Limits(firstMin, firstMax float32) *SplitEl {
	sp.sp.Limits(ui.SplitLimits{
		FirstMin: firstMin,
		FirstMax: firstMax,
	})
	return sp
}

// FullLimits constrains both panes using ui.SplitLimits.
func (sp *SplitEl) FullLimits(l ui.SplitLimits) *SplitEl {
	sp.sp.Limits(l)
	return sp
}

// Reset restores the split size to v when the divider is double-clicked.
func (sp *SplitEl) Reset(v float32) *SplitEl {
	sp.sp.Reset(v)
	return sp
}

// Second binds the tracked size/percent signal to the second pane instead of the first.
func (sp *SplitEl) Second() *SplitEl {
	sp.sp.Second()
	return sp
}

// Gap separates the two panes by v DIPs without drawing the 1px divider line.
func (sp *SplitEl) Gap(v float32) *SplitEl {
	sp.sp.Gap(v)
	return sp
}

// Fill stretches the split container to fill both width and height of its parent.
func (sp *SplitEl) Fill() *SplitEl {
	sp.sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	return sp
}

// FillWidth stretches the split container horizontally.
func (sp *SplitEl) FillWidth() *SplitEl {
	sp.sp.Style(s.Width(s.Fill))
	return sp
}

// Grow sets the flex grow factor of the split container.
func (sp *SplitEl) Grow(f float32) *SplitEl {
	sp.sp.Style(s.Grow(f))
	return sp
}

// OnChange registers a callback invoked when the user moves or resets the divider.
func (sp *SplitEl) OnChange(fn func()) *SplitEl {
	sp.sp.OnChange(fn)
	return sp
}

// Element returns the underlying ui.Element.
func (sp *SplitEl) Element() ui.Element {
	return sp.sp.Element
}
