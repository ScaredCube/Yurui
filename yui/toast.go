package yui

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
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

func parseToneType(s string) Tone {
	switch s {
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
func ShowToast(c *ui.Context, title, description string, tone Tone) string {
	return c.AddToast(ui.Toast{
		Title:       title,
		Description: description,
		Type:        toneTypeName(tone),
	})
}

// ShowToastAction queues a longer-lived notification with an interactive action button.
func ShowToastAction(c *ui.Context, title, description string, tone Tone, actionLabel string, onAction func()) string {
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
func ToastViewport(c *ui.Context) ui.Element {
	tok := theme.Current(c)
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(20).AlignItems(ui.End).Gap(8)

		for _, t := range toasts {
			parts := ui.ToastBase(c, t)
			tone := parseToneType(t.Type)
			accent, _, _, _ := toneColors(tok, tone)

			tint := tok.BgSurface.Alpha(0.80)
			rim := tok.BorderSubtle
			if tok.IsDark {
				tint = tok.BgElevated.Alpha(0.74)
				rim = ui.RGBA(255, 255, 255, 0.10)
			}

			parts.Root.Row().
				Width(340).
				Padding(12, 14).
				Gap(10).
				AlignItems(ui.Center).
				Material(glass.Blur{Radius: 14}).
				Border(1, rim).
				Radius(tok.Radius.Container).
				Shadow(0, 8, 24, 0, tok.ShadowSubtle).
				Transition(motion.ToastTransition()).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, tint, tok.Radius.Container)
				})

			parts.Root.Children(func() {
				ui.Box(c).
					Width(3).
					AlignSelf(ui.Stretch).
					MinHeight(24).
					Radius(1.5).
					Background(accent).
					Shrink(0)

				ui.Column(c).Grow(1).Gap(2).Children(func() {
					if t.Title != "" {
						ui.Text(c, t.Title).
							FontSize(tok.Type.Body).
							FontWeight(600).
							TextColor(tok.TextPrimary)
					}
					if t.Description != "" {
						ui.Text(c, t.Description).
							FontSize(tok.Type.Caption).
							TextColor(tok.TextSecondary)
					}
				})

				if t.Action != "" {
					act := parts.ActionButton()
					bg := tok.BgMuted.Alpha(0.75)
					border := rim
					if act.Pressed() {
						bg = tok.BgPressed
					} else if act.Hovered() {
						bg = tok.BgHover
					}
					act.Height(26).
						PaddingX(10).
						Radius(tok.Radius.Control).
						Background(bg).
						Border(1, border).
						Cursor(ui.CursorPointer).
						Children(func() {
							ui.Text(c, t.Action).
								SingleLine().
								FontSize(tok.Type.Caption).
								FontWeight(500).
								TextColor(tok.TextPrimary)
						})
				}

				cls := parts.CloseButton().Label("Close")
				clsBg := ui.Transparent
				clsFg := tok.TextSecondary
				if cls.Pressed() {
					clsBg = tok.BgPressed.Alpha(0.7)
					clsFg = tok.TextPrimary
				} else if cls.Hovered() {
					clsBg = tok.BgHover.Alpha(0.7)
					clsFg = tok.TextPrimary
				}
				cls.Size(24, 24).
					Center().
					Radius(tok.Radius.Control).
					Background(clsBg).
					Cursor(ui.CursorPointer).
					Children(func() {
						ui.Icon(c, IconClose()).
							Size(14, 14).
							TextColor(clsFg)
					})
			})
		}
	})
}
