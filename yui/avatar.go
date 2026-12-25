package yui

import (
	"hash/fnv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// AvatarShape selects the corner geometry of an Avatar.
type AvatarShape uint8

const (
	// AvatarCircle renders a circular avatar (default).
	AvatarCircle AvatarShape = iota
	// AvatarRounded renders a rounded-square avatar.
	AvatarRounded
)

// AvatarStatus renders an optional presence indicator dot on an Avatar.
type AvatarStatus uint8

const (
	AvatarStatusNone AvatarStatus = iota
	AvatarOnline
	AvatarBusy
	AvatarAway
	AvatarOffline
)

// AvatarEl renders a user or entity avatar with image, icon, or initials fallback
// and an optional presence status indicator.
type AvatarEl struct {
	el          ui.Element
	imgFn       *ui.Signal[func() ui.ImageSource]
	iconFn      *ui.Signal[func() *ui.SVG]
	size        *ui.Signal[ControlSize]
	diameter    *ui.Signal[float32]
	shape       *ui.Signal[AvatarShape]
	statusFn    *ui.Signal[func() AvatarStatus]
	tone        *ui.Signal[Tone]
	hasTone     *ui.Signal[bool]
	customBg    *ui.Signal[s.Color]
	customFg    *ui.Signal[s.Color]
	hasCustom   *ui.Signal[bool]
	ringCutout  *ui.Signal[bool]
}

func imageSourceGetter(v any) func() ui.ImageSource {
	switch x := v.(type) {
	case nil:
		return func() ui.ImageSource { return nil }
	case ui.ImageSource:
		if isNilAny(x) {
			return func() ui.ImageSource { return nil }
		}
		return func() ui.ImageSource { return x }
	case func() ui.ImageSource:
		if x == nil {
			return func() ui.ImageSource { return nil }
		}
		return x
	case interface{ Get() ui.ImageSource }:
		if isNilAny(x) {
			return func() ui.ImageSource { return nil }
		}
		return x.Get
	case func() *ui.Bitmap:
		if x == nil {
			return func() ui.ImageSource { return nil }
		}
		return func() ui.ImageSource {
			bm := x()
			if bm == nil {
				return nil
			}
			return bm
		}
	case interface{ Get() *ui.Bitmap }:
		if isNilAny(x) {
			return func() ui.ImageSource { return nil }
		}
		return func() ui.ImageSource {
			bm := x.Get()
			if bm == nil {
				return nil
			}
			return bm
		}
	default:
		return func() ui.ImageSource { return nil }
	}
}

func avatarStatusGetter(v any) func() AvatarStatus {
	switch x := v.(type) {
	case AvatarStatus:
		return func() AvatarStatus { return x }
	case func() AvatarStatus:
		if x == nil {
			return func() AvatarStatus { return AvatarStatusNone }
		}
		return x
	case interface{ Get() AvatarStatus }:
		if isNilAny(x) {
			return func() AvatarStatus { return AvatarStatusNone }
		}
		return x.Get
	default:
		return func() AvatarStatus { return AvatarStatusNone }
	}
}

func avatarInitials(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "?"
	}
	parts := strings.Fields(trimmed)
	if len(parts) >= 2 {
		r1 := firstRune(parts[0])
		r2 := firstRune(parts[len(parts)-1])
		if r1 != 0 && r2 != 0 {
			return strings.ToUpper(string([]rune{r1, r2}))
		}
	}
	runes := []rune(trimmed)
	if len(runes) == 1 || runes[0] > 127 {
		return strings.ToUpper(string(runes[0]))
	}
	return strings.ToUpper(string(runes[:min(2, len(runes))]))
}

func firstRune(s string) rune {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
	}
	for _, r := range s {
		return r
	}
	return 0
}

func avatarDim(sz ControlSize, custom float32) float32 {
	if custom > 0 {
		return custom
	}
	switch sz {
	case SizeSM:
		return 26
	case SizeLG:
		return 44
	default:
		return 34
	}
}

var avatarFallbackAccents = [...]s.Color{
	s.Hex("#7C6AF2"), // lavender
	s.Hex("#D96B90"), // rose
	s.Hex("#3B8E82"), // teal
	s.Hex("#C9853B"), // ochre
	s.Hex("#5B82D6"), // slate blue
	s.Hex("#6B9E5A"), // sage
}

func avatarHashColor(name string, tok theme.Tokens) (bg, fg s.Color) {
	if strings.TrimSpace(name) == "" {
		return tok.BgMuted, tok.TextSecondary
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(name))))
	seed := avatarFallbackAccents[int(h.Sum32())%len(avatarFallbackAccents)]
	if tok.IsDark {
		bg = cachedMixOklab(seed, tok.BgElevated, 0.68)
		fg = cachedMixOklab(seed, tok.TextPrimary, 0.55)
	} else {
		bg = cachedMixOklab(seed, tok.BgSurface, 0.80)
		fg = cachedMixOklab(seed, tok.TextPrimary, 0.40)
	}
	return bg, fg
}

func avatarStatusColor(tok theme.Tokens, status AvatarStatus) s.Color {
	switch status {
	case AvatarOnline:
		return tok.Success
	case AvatarBusy:
		return tok.Danger
	case AvatarAway:
		return tok.Warning
	default:
		return tok.TextDisabled
	}
}

// Avatar creates a user or entity avatar with automatic initials fallback.
func Avatar[V ui.StringValue](name V) *AvatarEl {
	getName := stringGetter(name)
	tokSig := theme.Signal()

	av := &AvatarEl{
		imgFn:      ui.NewSignalFunc(func() ui.ImageSource { return nil }, nil).OwnedWrite(),
		iconFn:     ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		diameter:   ui.NewSignal(float32(0)).OwnedWrite(),
		shape:      ui.NewSignal(AvatarCircle).OwnedWrite(),
		statusFn:   ui.NewSignalFunc(func() AvatarStatus { return AvatarStatusNone }, nil).OwnedWrite(),
		tone:       ui.NewSignal(ToneNeutral).OwnedWrite(),
		hasTone:    ui.NewSignal(false).OwnedWrite(),
		customBg:   ui.NewSignal(s.Color{}).OwnedWrite(),
		customFg:   ui.NewSignal(s.Color{}).OwnedWrite(),
		hasCustom:  ui.NewSignal(false).OwnedWrite(),
		ringCutout: ui.NewSignal(false).OwnedWrite(),
	}

	resolveColors := func(tok theme.Tokens) (bg, fg s.Color) {
		if av.hasCustom.Get() {
			return av.customBg.Get(), av.customFg.Get()
		}
		if av.hasTone.Get() {
			_, tintBg, _, toneFg := toneColors(tok, av.tone.Get())
			return tintBg, toneFg
		}
		return avatarHashColor(getName(), tok)
	}

	av.el = ui.Box().
		Label(getName).
		Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				dim := avatarDim(av.size.Get(), av.diameter.Get())
				return s.Of(s.Width(dim), s.Height(dim))
			}),
		).
		Children(func() {
			// Inner clipped avatar disc/tile.
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					dim := avatarDim(av.size.Get(), av.diameter.Get())
					rad := dim / 2
					if av.shape.Get() == AvatarRounded {
						rad = min(tok.Radius.Container, dim*0.26)
					}
					bg, _ := resolveColors(tok)
					bw := float32(1)
					bc := tok.BorderSubtle
					if av.ringCutout.Get() {
						bw = 2
						bc = tok.BgSurface
					}
					return s.Of(
						s.Radius(rad),
						s.Background(bg),
						s.BorderWidth(bw),
						s.BorderColor(bc),
					)
				}),
			).Children(func() {
				hasImg := ui.NewMemo(func() bool { return av.imgFn.Get()() != nil })
				hasIcon := ui.NewMemo(func() bool { return !hasImg.Get() && av.iconFn.Get()() != nil })
				ui.Show(hasImg.Get, func() {
					ui.Image(func() ui.ImageSource { return av.imgFn.Get()() }).
						Fit(ui.Cover).
						Style(s.Width(s.Fill), s.Height(s.Fill))
				})
				ui.Show(hasIcon.Get, func() {
					ui.Icon(func() *ui.SVG { return av.iconFn.Get()() }).Style(s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						dim := avatarDim(av.size.Get(), av.diameter.Get())
						_, fg := resolveColors(tok)
						idim := max(dim*0.48, 12)
						return s.Of(s.Width(idim), s.Height(idim), s.TextColor(fg))
					}))
				})
				ui.Show(func() bool { return !hasImg.Get() && !hasIcon.Get() }, func() {
					ui.Text(func() string { return avatarInitials(getName()) }).Style(
						s.SingleLine(true),
						s.FontWeight(600),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							dim := avatarDim(av.size.Get(), av.diameter.Get())
							_, fg := resolveColors(tok)
							fs := max(dim*0.37, 10)
							return s.Of(s.FontSize(fs), s.TextColor(fg), displayFontAttr(tok))
						}),
					)
				})
			})

			// Optional presence dot anchored bottom-right.
			ui.Show(func() bool { return av.statusFn.Get()() != AvatarStatusNone }, func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Right(-1),
					s.Bottom(-1),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						dim := avatarDim(av.size.Get(), av.diameter.Get())
						dot := max(min(dim*0.38, 13), 10)
						bw := float32(2)
						if dim <= 28 {
							bw = 1.5
						}
						return s.Of(
							s.Width(dot),
							s.Height(dot),
							s.Radius(dot/2),
							s.BorderWidth(bw),
							s.Background(avatarStatusColor(tok, av.statusFn.Get()())),
							s.BorderColor(tok.BgSurface),
						)
					}),
				)
			})
		})

	return av
}

// Image sets the bitmap or image source displayed inside the avatar.
// Accepts ui.ImageSource, *ui.Bitmap, or a getter/signal of either.
func (a *AvatarEl) Image(src any) *AvatarEl {
	a.imgFn.Set(imageSourceGetter(src))
	return a
}

// Icon sets an SVG icon fallback shown when no image is provided.
func (a *AvatarEl) Icon(icon any) *AvatarEl {
	a.iconFn.Set(svgGetter(icon))
	return a
}

// Size sets the preset avatar diameter (SizeSM 26px, SizeMD 34px, SizeLG 44px).
func (a *AvatarEl) Size(sz ControlSize) *AvatarEl {
	a.size.Set(sz)
	return a
}

// Diameter overrides the avatar size in DIPs.
func (a *AvatarEl) Diameter(px float32) *AvatarEl {
	a.diameter.Set(px)
	return a
}

// Shape selects AvatarCircle or AvatarRounded.
func (a *AvatarEl) Shape(sh AvatarShape) *AvatarEl {
	a.shape.Set(sh)
	return a
}

// Status sets the presence indicator dot.
// Accepts AvatarStatus, func() AvatarStatus, or ui.Reader[AvatarStatus].
func (a *AvatarEl) Status(st any) *AvatarEl {
	a.statusFn.Set(avatarStatusGetter(st))
	return a
}

// Tone sets an explicit semantic tone instead of deterministic name hashing.
func (a *AvatarEl) Tone(t Tone) *AvatarEl {
	a.tone.Set(t)
	a.hasTone.Set(true)
	a.hasCustom.Set(false)
	return a
}

// Color sets custom background and foreground colors for initials/icon fallback.
func (a *AvatarEl) Color(bg, fg s.Color) *AvatarEl {
	a.customBg.Set(bg)
	a.customFg.Set(fg)
	a.hasCustom.Set(true)
	return a
}

// Element returns the underlying ui.Element.
func (a *AvatarEl) Element() ui.Element {
	return a.el
}

// AvatarMember describes one member rendered inside an AvatarGroup.
type AvatarMember struct {
	Name    string
	Image   ui.ImageSource
	Icon    *ui.SVG
	Tone    Tone
	UseTone bool
}

// AvatarGroupEl renders an overlapping row of avatars with an optional +N overflow chip.
type AvatarGroupEl struct {
	el       ui.Element
	maxShown *ui.Signal[int]
	size     *ui.Signal[ControlSize]
	diameter *ui.Signal[float32]
	shape    *ui.Signal[AvatarShape]
	overlap  *ui.Signal[float32]
}

// AvatarGroup creates an overlapping stack of avatars that folds excess members into +N.
func AvatarGroup[V ui.ListValue[AvatarMember]](members V) *AvatarGroupEl {
	getMembers := listGetter[AvatarMember](members)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	ag := &AvatarGroupEl{
		maxShown: ui.NewSignal(4).OwnedWrite(),
		size:     ui.NewSignal(SizeMD).OwnedWrite(),
		diameter: ui.NewSignal(float32(0)).OwnedWrite(),
		shape:    ui.NewSignal(AvatarCircle).OwnedWrite(),
		overlap:  ui.NewSignal(float32(0)).OwnedWrite(),
	}

	type groupSlot struct {
		idx    int
		member AvatarMember
	}

	visible := ui.NewMemoFunc(func() []groupSlot {
		all := getMembers()
		limit := ag.maxShown.Get()
		if limit > 0 && len(all) > limit {
			all = all[:limit]
		}
		out := make([]groupSlot, len(all))
		for i, m := range all {
			out[i] = groupSlot{idx: i, member: m}
		}
		return out
	}, nil)

	overflowNames := ui.NewMemoFunc(func() []string {
		all := getMembers()
		limit := ag.maxShown.Get()
		if limit <= 0 || len(all) <= limit {
			return nil
		}
		names := make([]string, 0, len(all)-limit)
		for _, m := range all[limit:] {
			if strings.TrimSpace(m.Name) != "" {
				names = append(names, m.Name)
			}
		}
		return names
	}, nil)

	overflowCount := ui.NewMemo(func() int {
		all := getMembers()
		limit := ag.maxShown.Get()
		if limit <= 0 || len(all) <= limit {
			return 0
		}
		return len(all) - limit
	})

	resolveOverlap := func() float32 {
		if ov := ag.overlap.Get(); ov > 0 {
			return ov
		}
		return avatarDim(ag.size.Get(), ag.diameter.Get()) * 0.28
	}

	ag.el = ui.Row().
		Style(s.Align(s.Center), s.NoShrink(true)).
		Children(func() {
			ui.For(visible, func(sl groupSlot) int { return sl.idx }, func(sl groupSlot) {
				m := sl.member
				idx := sl.idx
				av := Avatar(m.Name)
				av.ringCutout.Set(true)
				if m.Image != nil {
					av.Image(m.Image)
				}
				if m.Icon != nil {
					av.Icon(m.Icon)
				}
				if m.UseTone {
					av.Tone(m.Tone)
				}
				// Synchronize group-level sizing & shape reactively.
				ui.Effect(func() {
					av.size.Set(ag.size.Get())
					av.diameter.Set(ag.diameter.Get())
					av.shape.Set(ag.shape.Get())
				})
				if idx > 0 {
					av.Element().Style(s.Dynamic(func() s.Attr {
						return s.Margin(0, 0, 0, -resolveOverlap())
					}))
				}
				if strings.TrimSpace(m.Name) != "" {
					Tooltip(av.Element(), m.Name)
				}
			})

			ui.Show(func() bool { return overflowCount.Get() > 0 }, func() {
				moreChip := ui.Box().
					Style(
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.BorderWidth(2),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							dim := avatarDim(ag.size.Get(), ag.diameter.Get())
							rad := dim / 2
							if ag.shape.Get() == AvatarRounded {
								rad = min(tok.Radius.Container, dim*0.26)
							}
							return s.Of(
								s.Width(dim),
								s.Height(dim),
								s.Radius(rad),
								s.Margin(0, 0, 0, -resolveOverlap()),
								s.Background(tok.BgMuted),
								s.BorderColor(tok.BgSurface),
							)
						}),
					).
					Children(func() {
						ui.Text(func() string {
							n := overflowCount.Get()
							if n <= 0 {
								return ""
							}
							return "+" + itoaSmall(n)
						}).Style(
							s.SingleLine(true),
							s.FontWeight(600),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								dim := avatarDim(ag.size.Get(), ag.diameter.Get())
								return s.Of(
									s.FontSize(max(dim*0.34, 10)),
									s.TextColor(tok.TextSecondary),
									s.Font(tok.MonoFont()),
								)
							}),
						)
					})
				Tooltip(moreChip, func() string {
					names := overflowNames.Get()
					if len(names) > 0 {
						return strings.Join(names, ", ")
					}
					return locSig.Get().FormatMoreAvatars(overflowCount.Get())
				})
			})
		})

	return ag
}

func itoaSmall(n int) string {
	if n < 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			break
		}
	}
	return string(buf[i:])
}

// Max sets the maximum number of avatars rendered before collapsing into +N (default 4).
func (g *AvatarGroupEl) Max(n int) *AvatarGroupEl {
	if n < 1 {
		n = 1
	}
	g.maxShown.Set(n)
	return g
}

// Size sets the preset size of all avatars in the group.
func (g *AvatarGroupEl) Size(sz ControlSize) *AvatarGroupEl {
	g.size.Set(sz)
	return g
}

// Diameter overrides the diameter of all avatars in the group in DIPs.
func (g *AvatarGroupEl) Diameter(px float32) *AvatarGroupEl {
	g.diameter.Set(px)
	return g
}

// Shape sets AvatarCircle or AvatarRounded for all avatars in the group.
func (g *AvatarGroupEl) Shape(sh AvatarShape) *AvatarGroupEl {
	g.shape.Set(sh)
	return g
}

// Overlap overrides the horizontal overlap distance in DIPs.
func (g *AvatarGroupEl) Overlap(px float32) *AvatarGroupEl {
	g.overlap.Set(px)
	return g
}

// Element returns the underlying ui.Element.
func (g *AvatarGroupEl) Element() ui.Element {
	return g.el
}
