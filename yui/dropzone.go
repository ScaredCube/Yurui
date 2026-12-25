package yui

import (
	"math"
	"path/filepath"
	"strings"
	"weak"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// DropZoneEl is a dashed file drop target and click-to-browse trigger.
// It connects to MyGo's native OS file drag-and-drop events (OnFileDrop /
// OnFileDragOver) and opens the native OS file picker on click by default.
type DropZoneEl struct {
	el          ui.Element
	titleFn     *ui.Signal[func() string]
	descFn      *ui.Signal[func() string]
	fileNameFn  *ui.Signal[func() string]
	iconFn      *ui.Signal[func() *ui.SVG]
	accept      *ui.Signal[[]string]
	multiple    *ui.Signal[bool]
	compact     *ui.Signal[bool]
	disabledFn  *ui.Signal[func() bool]
	invalidFn   *ui.Signal[func() bool]
	disabled    *ui.Memo[bool]
	invalid     *ui.Memo[bool]
	dragOver    *ui.Signal[bool]
	onDrop      func([]string)
	onReject    func([]string)
	onBrowse    func()
	extraSlot   ui.Element
	hasChildren *ui.Signal[bool]
}

func normalizeDropExtensions(exts []string) []string {
	if len(exts) == 0 {
		return nil
	}
	out := make([]string, 0, len(exts))
	for _, raw := range exts {
		for _, part := range strings.Split(raw, ",") {
			ext := strings.ToLower(strings.TrimSpace(part))
			if ext == "" || ext == "*" || ext == "*.*" {
				continue
			}
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			out = append(out, ext)
		}
	}
	return out
}

func filterDroppedFiles(files, accept []string, multiple bool) (accepted, rejected []string) {
	if len(files) == 0 {
		return nil, nil
	}
	for _, f := range files {
		if len(accept) > 0 {
			ext := strings.ToLower(filepath.Ext(f))
			matched := false
			for _, a := range accept {
				if ext == a {
					matched = true
					break
				}
			}
			if !matched {
				rejected = append(rejected, f)
				continue
			}
		}
		accepted = append(accepted, f)
		if !multiple && len(accepted) >= 1 {
			break
		}
	}
	return accepted, rejected
}

// buildRoundedRectPath constructs a continuous rounded-rectangle vector path
// with smooth circular quarter-arcs at all four corners so Path.Dash traces
// dashes seamlessly around corners.
func buildRoundedRectPath(r ui.Rect, rad float32) *ui.Path {
	maxRad := min(r.W, r.H) / 2
	if rad < 0 {
		rad = 0
	} else if rad > maxRad {
		rad = maxRad
	}

	var path ui.Path
	if rad < 0.5 {
		path.MoveTo(r.X, r.Y)
		path.LineTo(r.X+r.W, r.Y)
		path.LineTo(r.X+r.W, r.Y+r.H)
		path.LineTo(r.X, r.Y+r.H)
		path.Close()
		return &path
	}

	const cornerSteps = 10
	appendArc := func(cx, cy float32, startDeg, endDeg float64) {
		for i := 1; i <= cornerSteps; i++ {
			a := (startDeg + (endDeg-startDeg)*float64(i)/cornerSteps) * math.Pi / 180.0
			path.LineTo(cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a)))
		}
	}

	x0, y0 := r.X, r.Y
	x1, y1 := r.X+r.W, r.Y+r.H

	path.MoveTo(x0+rad, y0)
	path.LineTo(x1-rad, y0)
	appendArc(x1-rad, y0+rad, -90, 0)
	path.LineTo(x1, y1-rad)
	appendArc(x1-rad, y1-rad, 0, 90)
	path.LineTo(x0+rad, y1)
	appendArc(x0+rad, y1-rad, 90, 180)
	path.LineTo(x0, y0+rad)
	appendArc(x0+rad, y0+rad, 180, 270)
	path.Close()
	return &path
}

// DropZone creates a Warm & Quiet dashed file drop target and native file picker trigger.
func DropZone() *DropZoneEl {
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	var ctxWeak weak.Pointer[ui.Context]
	if c := ui.Current(); c != nil {
		ctxWeak = weak.Make(c)
	}

	dz := &DropZoneEl{
		titleFn:     ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		descFn:      ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		fileNameFn:  ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		iconFn:      ui.NewSignalFunc(func() *ui.SVG { return IconFolderOpen() }, nil).OwnedWrite(),
		accept:      ui.NewSignalFunc[[]string](nil, nil).OwnedWrite(),
		multiple:    ui.NewSignal(true).OwnedWrite(),
		compact:     ui.NewSignal(false).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		invalidFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		dragOver:    ui.NewSignal(false).OwnedWrite(),
		hasChildren: ui.NewSignal(false).OwnedWrite(),
	}
	dz.disabled = ui.NewMemo(func() bool { return dz.disabledFn.Get()() })
	dz.invalid = ui.NewMemo(func() bool { return dz.invalidFn.Get()() })

	hovered := ui.NewSignal(false).OwnedWrite()
	activeDrag := ui.NewMemo(func() bool {
		return !dz.disabled.Get() && dz.dragOver.Get()
	})
	dragAnim := ui.AnimateTo(func() float32 {
		if activeDrag.Get() {
			return 1
		}
		return 0
	}, motion.Pop)

	deliverFiles := func(files []string) {
		if dz.disabled.Peek() || len(files) == 0 {
			return
		}
		accepted, rejected := filterDroppedFiles(files, dz.accept.Peek(), dz.multiple.Peek())
		if len(rejected) > 0 && dz.onReject != nil {
			dz.onReject(rejected)
		}
		if len(accepted) > 0 && dz.onDrop != nil {
			dz.onDrop(accepted)
		}
	}

	triggerBrowse := func() {
		if dz.disabled.Peek() {
			return
		}
		if dz.onBrowse != nil {
			dz.onBrowse()
			return
		}
		if !mygo.App.IsReady() {
			return
		}
		title := locSig.Peek().BrowseFiles
		mult := dz.multiple.Peek()
		acc := dz.accept.Peek()
		var filters []mygo.FileFilter
		if len(acc) > 0 {
			exts := make([]string, 0, len(acc))
			for _, a := range acc {
				exts = append(exts, strings.TrimPrefix(a, "."))
			}
			filters = []mygo.FileFilter{{
				Name:       strings.ToUpper(strings.Join(exts, ", ")),
				Extensions: exts,
			}}
		}
		go func() {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Title:    title,
				Multiple: mult,
				Filters:  filters,
			})
			if err != nil || len(paths) == 0 {
				return
			}
			if c := ctxWeak.Value(); c != nil {
				c.Post(func() {
					deliverFiles(paths)
				})
			}
		}()
	}

	dz.el = ui.Column().
		Focusable().
		Role(ui.RoleButton).
		Label(func() string {
			if custom := dz.titleFn.Get()(); custom != "" {
				return custom
			}
			return locSig.Get().BrowseFiles
		}).
		FocusRing(true).
		FocusRingOffset(1).
		Disabled(dz.disabled).
		OnHover(func(h bool) { hovered.Set(h) }).
		OnFileDragOver(func(over bool) {
			if dz.disabled.Peek() {
				dz.dragOver.Set(false)
				return
			}
			dz.dragOver.Set(over)
		}).
		OnFileDrop(func(files []string) {
			dz.dragOver.Set(false)
			deliverFiles(files)
		}).
		OnClick(triggerBrowse).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				triggerBrowse()
				return true
			}
			return false
		}).
		Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Overflow(s.Clip),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dis := dz.disabled.Get()
				inv := dz.invalid.Get()
				over := activeDrag.Get()
				hov := !dis && hovered.Get()
				compact := dz.compact.Get()

				bg := tok.BgSurface
				if dis {
					bg = tok.BgMuted
				} else if over {
					mixRatio := float32(0.88)
					if tok.IsDark {
						mixRatio = 0.80
					}
					bg = cachedMixOklab(tok.Accent, tok.BgSurface, mixRatio)
				} else if inv {
					mixRatio := float32(0.93)
					if tok.IsDark {
						mixRatio = 0.88
					}
					bg = cachedMixOklab(tok.Danger, tok.BgSurface, mixRatio)
				} else if hov {
					bg = tok.BgHover
				}

				cur := s.CursorPointer
				if dis {
					cur = s.CursorDefault
				}
				padY := float32(24)
				padX := float32(20)
				minH := float32(128)
				if compact {
					padY = 12
					padX = 14
					minH = 52
				}
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(bg),
					s.Padding(padY, padX),
					s.MinHeight(minH),
					s.Gap(8),
					s.Cursor(cur),
				)
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 4 || r.H <= 4 {
				return
			}
			tok := tokSig.Peek()
			dis := dz.disabled.Peek()
			inv := dz.invalid.Peek()
			over := activeDrag.Peek()
			hov := !dis && hovered.Peek()

			borderCol := tok.BorderStrong
			strokeW := float32(1.25)
			if dis {
				borderCol = tok.BorderSubtle
			} else if over {
				borderCol = tok.Accent
				strokeW = 1.75
			} else if inv {
				borderCol = tok.Danger
				strokeW = 1.5
			} else if hov {
				borderCol = cachedMixOklab(tok.Accent, tok.BorderStrong, 0.55)
			}

			inset := ui.Rect{
				X: r.X + strokeW/2,
				Y: r.Y + strokeW/2,
				W: r.W - strokeW,
				H: r.H - strokeW,
			}
			rad := max(tok.Radius.Container-strokeW/2, 0)
			rr := buildRoundedRectPath(inset, rad)
			p.StrokePath(rr.Dash(0, 6, 4), strokeW, borderCol)
		}).
		Children(func() {
			ui.Show(func() bool { return dz.compact.Get() }, func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Width(s.Fill)).Children(func() {
					renderDropZoneIcon(dz, tokSig, dragAnim, activeDrag, 18, 30)
					ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
						renderDropZoneText(dz, tokSig, locSig, activeDrag, false)
					})
				})
			})
			ui.Show(func() bool { return !dz.compact.Get() }, func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
					renderDropZoneIcon(dz, tokSig, dragAnim, activeDrag, 22, 40)
					ui.Column().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
						renderDropZoneText(dz, tokSig, locSig, activeDrag, true)
					})
				})
			})

			ui.Show(func() bool { return strings.TrimSpace(dz.fileNameFn.Get()()) != "" }, func() {
				ui.Row().Style(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(6),
					s.MaxWidth(s.Fill),
					s.Padding(2, 8, 0, 8),
				).Children(func() {
					ui.Icon(IconFile()).Style(
						s.Width(13),
						s.Height(13),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							fg := tok.Accent
							if dz.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.TextColor(fg)
						}),
					)
					ui.Text(func() string { return dz.fileNameFn.Get()() }).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							fg := tok.TextPrimary
							if dz.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(fg), s.Font(tok.MonoFont()))
						}),
					)
				})
			})

			dz.extraSlot = ui.Column().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(6),
				s.Dynamic(func() s.Attr {
					if !dz.hasChildren.Get() {
						return s.Of(s.Height(0), s.Overflow(s.Clip))
					}
					return s.Padding(4, 0, 0, 0)
				}),
			)
		})

	ui.Effect(func() {
		tokSig.Get()
		dz.disabled.Get()
		dz.invalid.Get()
		activeDrag.Get()
		hovered.Get()
		dz.el.Repaint()
	})

	return dz
}

func renderDropZoneIcon(dz *DropZoneEl, tokSig ui.Reader[theme.Tokens], dragAnim *ui.Animated, activeDrag *ui.Memo[bool], iconDim, badgeDim float32) {
	ui.Show(func() bool { return dz.iconFn.Get()() != nil }, func() {
		ui.Box().Style(
			s.NoShrink(true),
			s.Width(badgeDim),
			s.Height(badgeDim),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				over := activeDrag.Get()
				dis := dz.disabled.Get()
				bg := tok.BgMuted
				if over && !dis {
					mixRatio := float32(0.82)
					if tok.IsDark {
						mixRatio = 0.72
					}
					bg = cachedMixOklab(tok.Accent, tok.BgSurface, mixRatio)
				}
				lift := -2.5 * dragAnim.Get()
				return s.Of(
					s.Radius(badgeDim/2),
					s.Background(bg),
					s.Y(lift),
				)
			}),
		).Children(func() {
			ui.Icon(func() *ui.SVG { return dz.iconFn.Get()() }).Style(
				s.Width(iconDim),
				s.Height(iconDim),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					fg := tok.TextSecondary
					if dz.disabled.Get() {
						fg = tok.TextDisabled
					} else if activeDrag.Get() {
						fg = tok.Accent
					} else if dz.invalid.Get() {
						fg = tok.Danger
					}
					return s.TextColor(fg)
				}),
			)
		})
	})
}

func renderDropZoneText(dz *DropZoneEl, tokSig ui.Reader[theme.Tokens], locSig ui.Reader[Locale], activeDrag *ui.Memo[bool], center bool) {
	ui.Text(func() string {
		if activeDrag.Get() {
			return locSig.Get().DropZoneActive
		}
		if custom := dz.titleFn.Get()(); custom != "" {
			return custom
		}
		return locSig.Get().DropZoneTitle
	}).Style(
		s.FontWeight(500),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			fg := tok.TextPrimary
			if dz.disabled.Get() {
				fg = tok.TextDisabled
			} else if activeDrag.Get() {
				fg = tok.Accent
			}
			align := s.Start
			if center {
				align = s.Center
			}
			return s.Of(s.FontSize(tok.Type.Body), s.TextColor(fg), s.TextAlign(align))
		}),
	)

	ui.Show(func() bool { return dz.descFn.Get()() != "" }, func() {
		ui.Text(func() string { return dz.descFn.Get()() }).Style(
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				fg := tok.TextSecondary
				if dz.disabled.Get() {
					fg = tok.TextDisabled
				} else if dz.invalid.Get() {
					fg = tok.Danger
				}
				align := s.Start
				if center {
					align = s.Center
				}
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(fg), s.TextAlign(align))
			}),
		)
	})
}

// Title sets the primary prompt text (defaults to Locale.DropZoneTitle).
// Accepts string, func() string, or ui.Reader[string].
func (d *DropZoneEl) Title(title any) *DropZoneEl {
	d.titleFn.Set(anyStringGetter(title))
	return d
}

// Description sets the optional secondary hint below the title.
// Accepts string, func() string, or ui.Reader[string].
func (d *DropZoneEl) Description(desc any) *DropZoneEl {
	d.descFn.Set(anyStringGetter(desc))
	return d
}

// FileName displays a centered selected filename below the prompt when non-empty.
// Accepts string, func() string, or ui.Reader[string].
func (d *DropZoneEl) FileName(name any) *DropZoneEl {
	d.fileNameFn.Set(anyStringGetter(name))
	return d
}

// Icon overrides the leading/centered SVG icon (pass nil to hide).
func (d *DropZoneEl) Icon(icon any) *DropZoneEl {
	d.iconFn.Set(svgGetter(icon))
	return d
}

// Accept restricts dropped and browsed files to the given file extensions (e.g. ".png", ".jpg", "pdf").
func (d *DropZoneEl) Accept(exts ...string) *DropZoneEl {
	d.accept.Set(normalizeDropExtensions(exts))
	return d
}

// Multiple controls whether multiple files can be selected or dropped (defaults to true).
func (d *DropZoneEl) Multiple(on bool) *DropZoneEl {
	d.multiple.Set(on)
	return d
}

// Compact switches to a slimmer horizontal drop bar layout.
func (d *DropZoneEl) Compact(on bool) *DropZoneEl {
	d.compact.Set(on)
	return d
}

// Disabled disables drag-and-drop and click interactions.
func (d *DropZoneEl) Disabled(dis any) *DropZoneEl {
	d.disabledFn.Set(anyBoolGetter(dis))
	return d
}

// Invalid marks the drop zone with a danger border and caption tint.
func (d *DropZoneEl) Invalid(bad any) *DropZoneEl {
	d.invalidFn.Set(anyBoolGetter(bad))
	return d
}

// Width fixes the drop zone width in DIPs.
func (d *DropZoneEl) Width(w float32) *DropZoneEl {
	d.el.Style(s.Width(w))
	return d
}

// FillWidth stretches the drop zone to fill its parent's width.
func (d *DropZoneEl) FillWidth() *DropZoneEl {
	d.el.Style(s.Width(s.Fill))
	return d
}

// Height fixes the drop zone height in DIPs.
func (d *DropZoneEl) Height(h float32) *DropZoneEl {
	d.el.Style(s.Height(h))
	return d
}

// MinHeight sets the minimum height in DIPs.
func (d *DropZoneEl) MinHeight(h float32) *DropZoneEl {
	d.el.Style(s.MinHeight(h))
	return d
}

// OnDrop registers a callback invoked with accepted file paths dropped or picked via the OS dialog.
func (d *DropZoneEl) OnDrop(fn func(files []string)) *DropZoneEl {
	d.onDrop = fn
	return d
}

// OnReject registers a callback invoked with file paths rejected by Accept.
func (d *DropZoneEl) OnReject(fn func(rejected []string)) *DropZoneEl {
	d.onReject = fn
	return d
}

// OnBrowse overrides the default native OS file picker triggered on click/keyboard activation.
func (d *DropZoneEl) OnBrowse(fn func()) *DropZoneEl {
	d.onBrowse = fn
	return d
}

// Children attaches optional custom content below the prompt.
func (d *DropZoneEl) Children(fn func()) *DropZoneEl {
	if fn != nil {
		d.hasChildren.Set(true)
		d.extraSlot.Children(fn)
	}
	return d
}

// Element returns the underlying ui.Element.
func (d *DropZoneEl) Element() ui.Element {
	return d.el
}
