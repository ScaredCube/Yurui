package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type dropdownStateKey struct{}

type dropdownState struct {
	open        bool
	placeholder string
}

// DropdownEl is a fluent-builder select dropdown built on ui.MenuBase + ui.Overlay.
type DropdownEl struct {
	c             *ui.Context
	host          ui.Element
	trigger       ui.Element
	panel         ui.Element
	iconSlot      ui.Element
	iconEl        ui.Element
	labelEl       ui.Element
	chevronEl     ui.Element
	optionTextEls []ui.Element
	state         *dropdownState
	selected      *int
	options       []string
	tok           theme.Tokens
	size          ControlSize
	width         float32
	fillWidth     bool
	disabled      bool
	changed       bool
	mono          bool
	textColor     ui.Color
	hasTextColor  bool
	optionColor   func(int) ui.Color
	icon          *ui.SVG
}

// Dropdown creates a select dropdown bound to *selected over options.
func Dropdown(c *ui.Context, selected *int, options []string) *DropdownEl {
	tok := theme.Current(c)
	host := ui.Box(c).Shrink(0)
	st := ui.Local(host, dropdownStateKey{}, func() dropdownState {
		return dropdownState{placeholder: "Select..."}
	})
	if st == nil {
		st = &dropdownState{placeholder: "Select..."}
	}

	d := &DropdownEl{
		c:        c,
		host:     host,
		state:    st,
		selected: selected,
		options:  options,
		tok:      tok,
		size:     SizeMD,
	}

	sel := -1
	if selected != nil {
		sel = *selected
	}

	display := st.placeholder
	hasSel := sel >= 0 && sel < len(options)
	if hasSel {
		display = options[sel]
	}

	var menu ui.MenuParts
	host.Children(func() {
		menu = ui.MenuBase(c, &st.open)
		d.trigger = menu.Trigger
		d.trigger.
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Gap(tok.Space.SM).
			Radius(tok.Radius.Control).
			FocusRing(true).
			FocusRingColor(tok.FocusRing).
			FocusRingOffset(1).
			Transition(motion.ColorTransition())

		d.trigger.Children(func() {
			ui.Row(c).Grow(1).AlignItems(ui.Center).MinWidth(0).Children(func() {
				d.iconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
				d.labelEl = ui.Text(c, display).SingleLine()
			})
			d.chevronEl = ui.Icon(c, IconChevronDown()).Size(14, 14).Shrink(0)
		})

		d.panel = menu.Popup(func(panel ui.Element) {
			minW := d.trigger.Bounds().W
			if minW < 160 {
				minW = 160
			}
			panel.Background(tok.BgElevated).
				Border(1, tok.BorderSubtle).
				Radius(tok.Radius.Container).
				Padding(4).
				Gap(2).
				MinWidth(minW).
				Shadow(0, 6, 16, 0, tok.ShadowOverlay).
				Transition(motion.OverlayTransition())

			for i, opt := range options {
				idx := i
				isChosen := idx == sel
				item := menu.RadioItem(isChosen)
				item.Height(28).
					PaddingX(8).
					Radius(tok.Radius.Control).
					Justify(ui.SpaceBetween).
					AlignItems(ui.Center).
					Gap(tok.Space.MD).
					Cursor(ui.CursorPointer)

				fg := tok.TextPrimary
				if item.Highlighted() {
					item.Background(tok.BgHover)
				}
				fw := 400
				if isChosen {
					fw = 600
				}

				item.Children(func() {
					optText := ui.Text(c, opt).
						SingleLine().
						FontSize(tok.Type.Body).
						FontWeight(fw).
						TextColor(fg)
					d.optionTextEls = append(d.optionTextEls, optText)
					if isChosen {
						ui.Icon(c, IconCheck()).
							Size(14, 14).
							Shrink(0).
							TextColor(tok.Accent)
					}
				})

				if item.Clicked() && selected != nil {
					if *selected != idx {
						*selected = idx
						d.changed = true
					}
				}
			}
		})
	})

	d.sync(hasSel)
	return d
}

func (d *DropdownEl) sync(hasSel bool) {
	tok := d.tok
	h := controlHeight(tok, d.size)
	fs := controlFontSize(tok, d.size)

	px := float32(10)
	switch d.size {
	case SizeSM:
		px = 8
	case SizeLG:
		px = 12
	}

	bg := tok.BgSurface
	border := tok.BorderSubtle
	fg := tok.TextPrimary
	if !hasSel {
		fg = tok.TextDisabled
	}
	chevFg := tok.TextSecondary

	if d.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
		chevFg = tok.TextDisabled
		d.trigger.Cursor(ui.CursorDefault)
	} else {
		d.trigger.Cursor(ui.CursorPointer)
		if d.state.open {
			border = tok.Accent
		} else if d.trigger.Hovered() {
			border = tok.BorderStrong
		}
	}

	d.trigger.Height(h).
		PaddingX(px).
		Radius(tok.Radius.Control).
		Background(bg).
		Border(1, border)

	if d.width > 0 {
		d.host.Width(d.width)
		d.trigger.FillWidth()
		if d.panel != (ui.Element{}) && d.width > 160 {
			d.panel.MinWidth(d.width)
		}
	} else if d.fillWidth {
		d.host.FillWidth()
		d.trigger.FillWidth()
	}

	if d.labelEl != (ui.Element{}) {
		labelFg := fg
		if !d.disabled {
			if d.hasTextColor {
				labelFg = d.textColor
			} else if d.optionColor != nil && hasSel && d.selected != nil {
				if col := d.optionColor(*d.selected); col != (ui.Color{}) {
					labelFg = col
					d.labelEl.FontWeight(600)
				}
			}
		}
		d.labelEl.FontSize(fs).TextColor(labelFg)
		if d.mono {
			d.labelEl.Font("monospace")
		}
	}
	for i, optEl := range d.optionTextEls {
		if optEl == (ui.Element{}) {
			continue
		}
		if d.mono {
			optEl.Font("monospace")
		}
		if d.optionColor != nil {
			if col := d.optionColor(i); col != (ui.Color{}) {
				optEl.TextColor(col).FontWeight(600)
			}
		}
	}
	if d.icon != nil && d.iconEl != (ui.Element{}) {
		iconDim := float32(14)
		if d.size == SizeSM {
			iconDim = 13
		} else if d.size == SizeLG {
			iconDim = 16
		}
		d.iconEl.Size(iconDim, iconDim).TextColor(chevFg)
		if d.iconSlot != (ui.Element{}) {
			d.iconSlot.Size(iconDim, iconDim).MarginRight(6)
		}
	} else if d.iconSlot != (ui.Element{}) {
		d.iconSlot.Size(0, 0).MarginRight(0)
	}
	if d.chevronEl != (ui.Element{}) {
		d.chevronEl.TextColor(chevFg)
	}

	scale := d.trigger.AnimateTo("press", motion.SubtlePressScale(d.trigger.Pressed(), d.disabled), motion.Press)
	d.trigger.TransformOrigin(0.5, 0.5).Transform(ui.Scaling(scale, scale))
}

func (d *DropdownEl) hasSelection() bool {
	return d.selected != nil && *d.selected >= 0 && *d.selected < len(d.options)
}

// Icon mounts a leading SVG icon on the dropdown trigger before the label.
// Passing nil clears it.
func (d *DropdownEl) Icon(icon *ui.SVG) *DropdownEl {
	if d.iconEl != (ui.Element{}) {
		d.iconEl.Size(0, 0).Opacity(0)
		d.iconEl = ui.Element{}
	}
	d.icon = icon
	if icon != nil && d.iconSlot != (ui.Element{}) {
		d.iconSlot.Children(func() {
			d.iconEl = ui.Icon(d.c, icon).Shrink(0)
		})
	}
	d.sync(d.hasSelection())
	return d
}

// Size sets the dropdown trigger height and font size.
func (d *DropdownEl) Size(s ControlSize) *DropdownEl {
	d.size = s
	d.sync(d.hasSelection())
	return d
}

// Width fixes the dropdown trigger width in DIPs.
func (d *DropdownEl) Width(w float32) *DropdownEl {
	d.width = w
	d.sync(d.hasSelection())
	return d
}

// FillWidth stretches the dropdown to fill its parent's width.
func (d *DropdownEl) FillWidth() *DropdownEl {
	d.fillWidth = true
	d.sync(d.hasSelection())
	return d
}

// Placeholder sets the placeholder shown when *selected is outside [0, len(options)).
func (d *DropdownEl) Placeholder(p string) *DropdownEl {
	if d.state != nil {
		d.state.placeholder = p
	}
	d.trigger.Label(p)
	return d
}

// Mono renders the dropdown trigger and options in a monospace font.
func (d *DropdownEl) Mono() *DropdownEl {
	d.mono = true
	d.sync(d.hasSelection())
	return d
}

// TextColor overrides the trigger display label color when enabled.
func (d *DropdownEl) TextColor(c ui.Color) *DropdownEl {
	d.textColor = c
	d.hasTextColor = true
	d.sync(d.hasSelection())
	return d
}

// OptionColor assigns a per-index semantic color to both the popup menu items
// and the selected trigger label (unless overridden by TextColor).
func (d *DropdownEl) OptionColor(fn func(int) ui.Color) *DropdownEl {
	d.optionColor = fn
	d.sync(d.hasSelection())
	return d
}

// Disabled disables opening the dropdown menu.
func (d *DropdownEl) Disabled(dis bool) *DropdownEl {
	d.disabled = dis
	d.trigger.Disabled(dis)
	if dis && d.state != nil {
		d.state.open = false
	}
	d.sync(d.hasSelection())
	return d
}

// Changed reports whether the user selected a new option on the current frame.
func (d *DropdownEl) Changed() bool {
	return d.changed
}

// Open reports whether the dropdown menu is currently open.
func (d *DropdownEl) Open() bool {
	return d.state != nil && d.state.open
}

// Element returns the underlying trigger host ui.Element.
func (d *DropdownEl) Element() ui.Element {
	return d.host
}
