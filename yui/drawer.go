package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// DrawerSide selects which window edge a modal Drawer slides in from.
type DrawerSide uint8

const (
	// DrawerRight anchors the drawer to the right edge of the window (default).
	DrawerRight DrawerSide = iota
	// DrawerLeft anchors the drawer to the left edge of the window.
	DrawerLeft
	// DrawerBottom anchors the drawer to the bottom edge of the window.
	DrawerBottom
)

// DrawerScope configures an open edge-anchored Drawer and builds its header,
// scrollable body, and footer.
type DrawerScope struct {
	panel  ui.Element
	open   *ui.Signal[bool]
	side   *ui.Signal[DrawerSide]
	size   *ui.Signal[float32]
	tokSig ui.Reader[theme.Tokens]
}

// Drawer renders an edge-anchored modal slide-over panel over a dimmed scrim while
// open is true. Clicking outside the drawer or pressing Escape closes it automatically.
func Drawer(open *ui.Signal[bool], fn func(d *DrawerScope)) {
	tokSig := theme.Signal()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		side := ui.NewSignal(DrawerRight).OwnedWrite()
		size := ui.NewSignal(float32(0)).OwnedWrite()

		scope := &DrawerScope{
			panel:  panel,
			open:   open,
			side:   side,
			size:   size,
			tokSig: tokSig,
		}
		if fn != nil {
			fn(scope)
		}

		backdrop.Style(
			s.Padding(0),
			motion.DrawerBackdropTransition(),
			s.Dynamic(func() s.Attr {
				scrim := s.RGBA(0, 0, 0, 0.34)
				if tokSig.Get().IsDark {
					scrim = s.RGBA(0, 0, 0, 0.54)
				}
				switch side.Get() {
				case DrawerLeft:
					return s.Of(
						s.Direction(s.Horizontal),
						s.Justify(s.Start),
						s.Align(s.Stretch),
						s.Background(scrim),
					)
				case DrawerBottom:
					return s.Of(
						s.Direction(s.Vertical),
						s.Justify(s.End),
						s.Align(s.Stretch),
						s.Background(scrim),
					)
				default:
					return s.Of(
						s.Direction(s.Horizontal),
						s.Justify(s.End),
						s.Align(s.Stretch),
						s.Background(scrim),
					)
				}
			}),
		)

		applyFrostedPanel(panel, tokSig, 16, 0.88, 0.82, func(theme.Tokens) float32 {
			return 0
		})

		panel.Style(
			s.Padding(0),
			s.Gap(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := size.Get()
				curSide := side.Get()
				rim := frostedBorderColor(tok)
				switch curSide {
				case DrawerLeft:
					if sz <= 0 {
						sz = 340
					}
					return s.Of(
						motion.DrawerPanelTransition(-100, 0),
						s.Width(s.Px(sz)),
						s.MaxWidth(s.Percent(92)),
						s.Height(s.Fill),
						s.Radius(0),
						s.Background(s.Transparent),
						s.BorderWidth(0, 1, 0, 0),
						s.BorderColor(rim),
						s.Shadow(s.BoxShadow{X: 8, Blur: 32, Color: tok.ShadowSubtle}),
					)
				case DrawerBottom:
					if sz <= 0 {
						sz = 300
					}
					return s.Of(
						motion.DrawerPanelTransition(0, 100),
						s.Width(s.Fill),
						s.Height(s.Px(sz)),
						s.MaxHeight(s.Percent(88)),
						s.Radius(12, 12, 0, 0),
						s.Background(s.Transparent),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(rim),
						s.Shadow(s.BoxShadow{Y: -8, Blur: 32, Color: tok.ShadowSubtle}),
					)
				default: // DrawerRight
					if sz <= 0 {
						sz = 360
					}
					return s.Of(
						motion.DrawerPanelTransition(100, 0),
						s.Width(s.Px(sz)),
						s.MaxWidth(s.Percent(92)),
						s.Height(s.Fill),
						s.Radius(0),
						s.Background(s.Transparent),
						s.BorderWidth(0, 0, 0, 1),
						s.BorderColor(rim),
						s.Shadow(s.BoxShadow{X: -8, Blur: 32, Color: tok.ShadowSubtle}),
					)
				}
			}),
		)
	})
}

// Side selects the edge the drawer slides in from (DrawerRight, DrawerLeft, or DrawerBottom).
func (d *DrawerScope) Side(side DrawerSide) *DrawerScope {
	d.side.Set(side)
	return d
}

// Size overrides the drawer panel width (for Left/Right) or height (for Bottom) in DIPs.
func (d *DrawerScope) Size(px float32) *DrawerScope {
	if px > 0 {
		d.size.Set(px)
	}
	return d
}

// Close closes the drawer by setting open to false.
func (d *DrawerScope) Close() {
	if d.open != nil {
		d.open.Set(false)
	}
}

// Header renders the drawer title, optional description, close button, and bottom hairline.
func (d *DrawerScope) Header(title, description string) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Justify(s.SpaceBetween),
		s.Align(s.Start),
		s.Padding(18, 20, 14, 20),
		s.Dynamic(func() s.Attr {
			tok := d.tokSig.Get()
			return s.Of(
				s.Gap(tok.Space.MD),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.BorderSubtle),
			)
		}),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			if title != "" {
				ui.Text(title).Style(
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := d.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Title), s.TextColor(tok.TextPrimary), displayFontAttr(tok))
					}),
				)
			}
			if description != "" {
				ui.Text(description).Style(
					s.Dynamic(func() s.Attr {
						tok := d.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			}
		})

		locSig := LocaleSignal()
		IconButton(func() string { return locSig.Get().CloseDrawer }, IconClose()).Size(SizeSM).OnClick(d.Close)
	})
}

// Body builds the main scrollable content area of the drawer.
func (d *DrawerScope) Body(fn func()) {
	if fn == nil {
		return
	}
	Scroll().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(16, 20),
			s.Dynamic(func() s.Attr { return s.Gap(d.tokSig.Get().Space.MD) }),
		).Children(fn)
	})
}

// Footer builds the pinned right-aligned action row at the bottom of the drawer.
func (d *DrawerScope) Footer(fn func()) {
	if fn == nil {
		return
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Justify(s.End),
		s.Align(s.Center),
		s.Padding(12, 20),
		s.Dynamic(func() s.Attr {
			tok := d.tokSig.Get()
			return s.Of(
				s.Gap(tok.Space.SM),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(tok.BorderSubtle),
			)
		}),
	).Children(fn)
}

// Panel returns the underlying drawer panel ui.Element.
func (d *DrawerScope) Panel() ui.Element {
	return d.panel
}
