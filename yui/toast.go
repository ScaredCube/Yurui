package yui

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func toneTypeName(t Tone) string {
	switch t {
	case ToneAccent:
		return "accent"
	case ToneSuccess:
		return "success"
	case ToneWarning:
		return "warning"
	case ToneDanger:
		return "danger"
	default:
		return "neutral"
	}
}

func parseToneType(kind string) Tone {
	switch kind {
	case "accent":
		return ToneAccent
	case "success":
		return ToneSuccess
	case "warning":
		return ToneWarning
	case "danger":
		return ToneDanger
	default:
		return ToneNeutral
	}
}

// ShowToast queues a transient notification in ToastViewport and returns its ID.
func ShowToast(title, description string, tone Tone) string {
	c := ui.Current()
	if c == nil {
		return ""
	}
	return c.AddToast(ui.Toast{
		Title:       title,
		Description: description,
		Type:        toneTypeName(tone),
	})
}

// ShowToastAction queues a longer-lived notification with an interactive action button.
func ShowToastAction(title, description string, tone Tone, actionLabel string, onAction func()) string {
	c := ui.Current()
	if c == nil {
		return ""
	}
	return c.AddToast(ui.Toast{
		Title:       title,
		Description: description,
		Type:        toneTypeName(tone),
		Timeout:     8 * time.Second,
		Action:      actionLabel,
		OnAction:    onAction,
	})
}

// ToastViewport renders active notifications in the bottom-right corner with a
// translucent frosted-glass backdrop, whisper-thin border, and spring stack transitions.
func ToastViewport() {
	tokSig := theme.Signal()
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(
			s.Position(s.Absolute),
			s.Right(20),
			s.Bottom(20),
			s.Align(s.End),
			s.Gap(8),
		)
	}, func(t ui.ToastParts) {
		tone := parseToneType(t.Type)

		t.Root.
			Material(glass.Blur{Radius: 14}).
			Style(
				s.Direction(s.Horizontal),
				s.Width(340),
				s.Padding(12, 14),
				s.Gap(10),
				s.Align(s.Center),
				s.Background(s.Transparent),
				s.BorderWidth(1),
				motion.ToastTransition(),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					rim := tok.BorderSubtle
					if tok.IsDark {
						rim = s.RGBA(255, 255, 255, 0.10)
					}
					return s.Of(
						s.BorderColor(rim),
						s.Radius(tok.Radius.Container),
						s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
					)
				}),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				tok := tokSig.Peek()
				tint := tok.BgSurface.Alpha(0.80)
				if tok.IsDark {
					tint = tok.BgElevated.Alpha(0.74)
				}
				p.Fill(r, tint, tok.Radius.Container)
			})

		ui.Effect(func() {
			tokSig.Get()
			t.Root.Repaint()
		})

		ui.Box().Style(
			s.Width(3),
			s.AlignSelf(s.Stretch),
			s.MinHeight(24),
			s.Radius(1.5),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				accent, _, _, _ := toneColors(tokSig.Get(), tone)
				return s.Background(accent)
			}),
		)

		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			if t.Title != "" {
				ui.Text(t.Title).Style(
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
			}
			if t.Description != "" {
				ui.Text(t.Description).Style(
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			}
		})

		if t.Action != "" {
			// Do NOT overwrite OnFocus on ActionButton; ToastParts uses OnFocus to pause dismiss timers.
			t.ActionButton().
				Style(
					s.Height(26),
					s.PaddingX(10),
					s.BorderWidth(1),
					s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						rim := tok.BorderSubtle
						if tok.IsDark {
							rim = s.RGBA(255, 255, 255, 0.10)
						}
						return s.Of(
							s.Radius(tok.Radius.Control),
							s.Background(tok.BgMuted.Alpha(0.75)),
							s.BorderColor(rim),
							s.Hover(s.Background(tok.BgHover)),
							s.Pressed(s.Background(tok.BgPressed)),
						)
					}),
				).
				Children(func() {
					ui.Text(t.Action).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
						}),
					)
				})
		}

		// Do NOT overwrite OnFocus on CloseButton; ToastParts uses OnFocus to pause dismiss timers.
		locSig := LocaleSignal()
		t.CloseButton().
			Label(func() string { return locSig.Get().Close }).
			Style(
				s.Width(24),
				s.Height(24),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.Background(s.Transparent),
						s.Hover(s.Background(tok.BgHover.Alpha(0.7))),
						s.Pressed(s.Background(tok.BgPressed.Alpha(0.7))),
					)
				}),
			).
			Children(func() {
				ui.Icon(IconClose()).Style(
					s.Width(14),
					s.Height(14),
					s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
				)
			})
	})
}
