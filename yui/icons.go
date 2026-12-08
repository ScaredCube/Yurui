package yui

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// IconPainter draws a resolution-independent vector icon inside r using fg.
type IconPainter = func(p *ui.Painter, r ui.Rect, fg ui.Color)

func iconSquare(r ui.Rect) (cx, cy, s float32) {
	cx = r.X + r.W/2
	cy = r.Y + r.H/2
	s = r.W
	if r.H < s {
		s = r.H
	}
	return cx, cy, s
}

// IconPlus draws a crisp centered "+" icon.
func IconPlus(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	arm := s * 0.32
	var h, v ui.Path
	h.MoveTo(cx-arm, cy).LineTo(cx+arm, cy)
	v.MoveTo(cx, cy-arm).LineTo(cx, cy+arm)
	p.StrokePath(&h, 1.6, fg)
	p.StrokePath(&v, 1.6, fg)
}

// IconClose draws a crisp centered "×" icon.
func IconClose(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	arm := s * 0.27
	var d1, d2 ui.Path
	d1.MoveTo(cx-arm, cy-arm).LineTo(cx+arm, cy+arm)
	d2.MoveTo(cx+arm, cy-arm).LineTo(cx-arm, cy+arm)
	p.StrokePath(&d1, 1.6, fg)
	p.StrokePath(&d2, 1.6, fg)
}

// IconPlay draws an optically centered filled right-pointing play triangle.
func IconPlay(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var tri ui.Path
	tri.MoveTo(cx-s*0.21, cy-s*0.33).
		LineTo(cx+s*0.39, cy).
		LineTo(cx-s*0.21, cy+s*0.33).
		Close()
	p.FillPath(&tri, fg)
}

// IconStar draws a symmetric 5-pointed filled star.
func IconStar(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	cy += s * 0.02
	outerR := float64(s * 0.44)
	innerR := float64(s * 0.19)

	var star ui.Path
	for i := 0; i < 10; i++ {
		rad := innerR
		if i%2 == 0 {
			rad = outerR
		}
		angle := (-90.0 + float64(i)*36.0) * math.Pi / 180.0
		x := cx + float32(rad*math.Cos(angle))
		y := cy + float32(rad*math.Sin(angle))
		if i == 0 {
			star.MoveTo(x, y)
		} else {
			star.LineTo(x, y)
		}
	}
	star.Close()
	p.FillPath(&star, fg)
}

// IconAlert draws a crisp exclamation warning mark.
func IconAlert(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var stem ui.Path
	stem.MoveTo(cx, cy-s*0.34).LineTo(cx, cy+s*0.08)
	p.StrokePath(&stem, 1.9, fg)

	var dot ui.Path
	dot.Circle(cx, cy+s*0.31, s*0.085)
	p.FillPath(&dot, fg)
}

// IconCheck draws a crisp centered checkmark.
func IconCheck(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var path ui.Path
	path.MoveTo(cx-s*0.30, cy+s*0.02).
		LineTo(cx-s*0.08, cy+s*0.24).
		LineTo(cx+s*0.32, cy-s*0.22)
	p.StrokePath(&path, 1.7, fg)
}

// IconCopy draws two offset rounded squares representing clipboard copy.
func IconCopy(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	w := s * 0.48
	back := ui.Rect{X: cx - s*0.33, Y: cy - s*0.33, W: w, H: w}
	front := ui.Rect{X: cx - s*0.13, Y: cy - s*0.13, W: w, H: w}
	var backPath ui.Path
	backPath.MoveTo(back.X+back.W*0.2, back.Y+back.H).
		LineTo(back.X, back.Y+back.H).
		LineTo(back.X, back.Y).
		LineTo(back.X+back.W, back.Y).
		LineTo(back.X+back.W, back.Y+back.H*0.2)
	p.StrokePath(&backPath, 1.4, fg)
	p.Stroke(front, fg, 2, 1.4)
}

// IconTrash draws a minimal delete/trash bin icon.
func IconTrash(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var lid, handle, body ui.Path
	handle.MoveTo(cx-s*0.12, cy-s*0.28).
		LineTo(cx-s*0.12, cy-s*0.36).
		LineTo(cx+s*0.12, cy-s*0.36).
		LineTo(cx+s*0.12, cy-s*0.28)
	lid.MoveTo(cx-s*0.34, cy-s*0.24).LineTo(cx+s*0.34, cy-s*0.24)
	body.MoveTo(cx-s*0.24, cy-s*0.22).
		LineTo(cx-s*0.20, cy+s*0.34).
		LineTo(cx+s*0.20, cy+s*0.34).
		LineTo(cx+s*0.24, cy-s*0.22)
	p.StrokePath(&handle, 1.4, fg)
	p.StrokePath(&lid, 1.5, fg)
	p.StrokePath(&body, 1.4, fg)
}

// IconPanelTop draws a compact window-header toggle icon.
func IconPanelTop(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	box := ui.Rect{X: cx - s*0.38, Y: cy - s*0.34, W: s * 0.76, H: s * 0.68}
	p.Stroke(box, fg, 2, 1.35)
	var bar ui.Path
	bar.MoveTo(box.X, box.Y+box.H*0.38).LineTo(box.X+box.W, box.Y+box.H*0.38)
	p.StrokePath(&bar, 1.35, fg)
}

// IconChevronLeft draws a crisp left-pointing chevron ("<").
func IconChevronLeft(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var path ui.Path
	path.MoveTo(cx+s*0.14, cy-s*0.28).
		LineTo(cx-s*0.16, cy).
		LineTo(cx+s*0.14, cy+s*0.28)
	p.StrokePath(&path, 1.6, fg)
}

// IconChevronRight draws a crisp right-pointing chevron (">").
func IconChevronRight(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	var path ui.Path
	path.MoveTo(cx-s*0.14, cy-s*0.28).
		LineTo(cx+s*0.16, cy).
		LineTo(cx-s*0.14, cy+s*0.28)
	p.StrokePath(&path, 1.6, fg)
}

// IconCalendar draws a clean calendar icon with header bar and top rings.
func IconCalendar(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	box := ui.Rect{X: cx - s*0.36, Y: cy - s*0.30, W: s * 0.72, H: s * 0.66}
	p.Stroke(box, fg, 2.2, 1.35)
	var bar, pinL, pinR ui.Path
	bar.MoveTo(box.X, box.Y+box.H*0.34).LineTo(box.X+box.W, box.Y+box.H*0.34)
	pinL.MoveTo(cx-s*0.16, box.Y-s*0.10).LineTo(cx-s*0.16, box.Y+s*0.08)
	pinR.MoveTo(cx+s*0.16, box.Y-s*0.10).LineTo(cx+s*0.16, box.Y+s*0.08)
	p.StrokePath(&bar, 1.35, fg)
	p.StrokePath(&pinL, 1.4, fg)
	p.StrokePath(&pinR, 1.4, fg)
}

// IconClock draws a clean circular clock face with 12-to-3 hands.
func IconClock(p *ui.Painter, r ui.Rect, fg ui.Color) {
	cx, cy, s := iconSquare(r)
	rad := s * 0.37
	circle := ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}
	p.Stroke(circle, fg, rad, 1.4)
	var hands ui.Path
	hands.MoveTo(cx, cy-rad*0.52).LineTo(cx, cy).LineTo(cx+rad*0.44, cy+rad*0.22)
	p.StrokePath(&hands, 1.4, fg)
}
