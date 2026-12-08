package yui

import "github.com/egoist/mygo/ui"

// SplitEl is a fluent-builder wrapper around MyGo's horizontal and vertical
// resizable split panes (supporting pointer drag, arrow keys, and double-click reset).
type SplitEl struct {
	el ui.Element
}

// Split lays out first and second side by side, storing the primary pane's DIP
// width in *size.
func Split(c *ui.Context, size *float32, first, second func()) *SplitEl {
	return &SplitEl{el: ui.Split(c, size, first, second)}
}

// SplitVertical lays out first above second, storing the primary pane's DIP
// height in *size.
func SplitVertical(c *ui.Context, size *float32, first, second func()) *SplitEl {
	return &SplitEl{el: ui.SplitVertical(c, size, first, second)}
}

// SplitPercent lays out first and second side by side by percentage (0..100).
func SplitPercent(c *ui.Context, pct *float32, first, second func()) *SplitEl {
	return &SplitEl{el: ui.SplitPercent(c, pct, first, second)}
}

// SplitVerticalPercent lays out first above second by percentage (0..100).
func SplitVerticalPercent(c *ui.Context, pct *float32, first, second func()) *SplitEl {
	return &SplitEl{el: ui.SplitVerticalPercent(c, pct, first, second)}
}

// Limits constrains the primary pane's minimum and maximum size in DIPs.
func (s *SplitEl) Limits(firstMin, firstMax float32) *SplitEl {
	s.el.SplitLimits(ui.SplitLimits{
		FirstMin: firstMin,
		FirstMax: firstMax,
	})
	return s
}

// FullLimits constrains both panes using ui.SplitLimits.
func (s *SplitEl) FullLimits(l ui.SplitLimits) *SplitEl {
	s.el.SplitLimits(l)
	return s
}

// Reset restores the split size to v when the divider is double-clicked.
func (s *SplitEl) Reset(v float32) *SplitEl {
	s.el.SplitReset(v)
	return s
}

// Second binds the tracked size/percent pointer to the second pane instead of the first.
func (s *SplitEl) Second() *SplitEl {
	s.el.SplitSecond()
	return s
}

// Gap separates the two panes by v DIPs without drawing the 1px divider line.
func (s *SplitEl) Gap(v float32) *SplitEl {
	s.el.SplitGap(v)
	return s
}

// Fill stretches the split container to fill both width and height of its parent.
func (s *SplitEl) Fill() *SplitEl {
	s.el.Fill()
	return s
}

// FillWidth stretches the split container horizontally.
func (s *SplitEl) FillWidth() *SplitEl {
	s.el.FillWidth()
	return s
}

// Grow sets the flex grow factor of the split container.
func (s *SplitEl) Grow(f float32) *SplitEl {
	s.el.Grow(f)
	return s
}

// Changed reports whether the user moved or reset the divider on the current frame.
func (s *SplitEl) Changed() bool {
	return s.el.Changed()
}

// Element returns the underlying ui.Element.
func (s *SplitEl) Element() ui.Element {
	return s.el
}
