package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"time"
)

// The sleeve is the existing 200px cover. Keep the exposed disc clear of
// the shuffle control at x=215 and the progress strip starting at y=378.
const (
	sleeveX    = COVER_CENTER_X + COVER_CENTER_SIZE/2
	sleeveEdge = COVER_CENTER_Y + COVER_CENTER_SIZE
	discRadius = 85
	labelSize  = 52
	discTravel = 112
)

type vinylSleeve struct {
	mu      sync.Mutex
	classic bool
	track   *Track
	disc    *image.RGBA
	label   *image.RGBA
	last    time.Time
	angle   float64
	speed   float64
	open    float64
}

func (app *MiyooPod) toggleSleeve() {
	v := &app.sleeve
	v.mu.Lock()
	v.classic = !v.classic
	v.last = time.Time{}
	v.open = 0
	v.mu.Unlock()
	app.drawCurrentScreen()
}

// The normal drawing path restores the clean cached background first.
// Between redraws the main input loop only needs to advance the disc.
func (app *MiyooPod) drawSleeve(now time.Time, redraw bool) {
	v := &app.sleeve
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.classic || app.CurrentScreen != ScreenNowPlaying || app.Locked ||
		app.OverlayVisible || app.PowerExitWarning || app.ShowingUpdatePrompt ||
		app.ErrorMessage != "" || app.NowPlayingBG == nil || app.Playing == nil ||
		app.Playing.Track == nil || app.Playing.State == StateStopped {
		v.last = time.Time{}
		return
	}
	playing := app.Playing.State == StatePlaying
	if !redraw && !v.last.IsZero() && ((!playing && v.speed == 0 && v.open == 1) ||
		now.Sub(v.last) < 48*time.Millisecond) {
		return
	}

	track := app.Playing.Track
	if v.track != track {
		v.track = track
		v.open, v.angle, v.speed = 0, 0, 0
		v.last = time.Time{}
	}
	if v.disc == nil {
		v.disc = newRecord()
	}
	if redraw || v.label == nil {
		// Read the actual displayed artwork, including the default cover.
		// Background art extraction can change it without a track change.
		v.captureLabel(app.NowPlayingBG)
	}
	v.advance(now, playing)
	v.paint(app.FB, app.NowPlayingBG)
	if !redraw {
		app.triggerRefresh()
	}
}

func (v *vinylSleeve) advance(now time.Time, playing bool) {
	dt := 0.0
	if !v.last.IsZero() {
		dt = min(0.15, max(0.0, now.Sub(v.last).Seconds()))
	}
	v.last = now
	v.open = min(1.0, v.open+dt/0.4)
	if playing {
		v.speed = min(1.0, v.speed+dt/0.25)
	} else {
		v.speed = max(0.0, v.speed-dt/0.35)
	}
	// 33 1/3 RPM is one turn every 1.8 seconds.
	v.angle = math.Mod(v.angle+dt*v.speed*(2*math.Pi/1.8), 2*math.Pi)
}

// Cache the grooves and reflected light once. Only the paper label turns
// relative to the stationary light source.
func newRecord() *image.RGBA {
	const r = discRadius
	img := image.NewRGBA(image.Rect(0, 0, 2*r+1, 2*r+1))
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			d := math.Sqrt(float64(x*x + y*y))
			if d > r {
				continue
			}
			light := math.Abs(0.86*float64(x) + 0.51*float64(y)) / max(d, 1)
			glint := math.Pow(light, 16)
			groove := math.Cos(d * 2.8)
			tone := 23 + 4*groove + glint*(44+10*groove)
			switch {
			case d > r-1:
				tone = 9
			case d > r-2 || math.Abs(d-27) < 0.65:
				tone = 86 + 42*glint
			case d < 32 || int(d)%15 == 1:
				tone = 13 + 19*glint
			}
			c := uint8(tone)
			img.SetRGBA(x+r, y+r, color.RGBA{c, c + 2, c + 6, 255})
		}
	}
	return img
}

func (v *vinylSleeve) captureLabel(bg *image.RGBA) {
	if v.label == nil {
		v.label = image.NewRGBA(image.Rect(0, 0, labelSize, labelSize))
	}
	const step = float64(COVER_CENTER_SIZE) / labelSize
	for y := 0; y < labelSize; y++ {
		for x := 0; x < labelSize; x++ {
			sx := COVER_CENTER_X + int((float64(x)+0.5)*step)
			sy := COVER_CENTER_Y + int((float64(y)+0.5)*step)
			v.label.SetRGBA(x, y, bg.RGBAAt(sx, sy))
		}
	}
}

func (v *vinylSleeve) paint(dst, bg *image.RGBA) {
	const r = discRadius
	const h = labelSize / 2
	const x0 = sleeveX - r
	area := image.Rect(x0, sleeveEdge, sleeveX+r+1, sleeveEdge+discTravel)
	draw.Draw(dst, area, bg, area.Min, draw.Src)
	// Ease the record out from behind the lower edge of the sleeve.
	p := 1 - v.open
	bottom := sleeveEdge + int(math.Round(discTravel*(1-p*p*p)))
	cy := bottom - 1 - r
	area.Max.Y = bottom
	draw.Draw(dst, area, v.disc, image.Pt(0, sleeveEdge-cy+r), draw.Over)

	s, c := math.Sincos(v.angle)
	for y := max(-h, sleeveEdge-cy); y <= h; y++ {
		for x := -h; x <= h; x++ {
			d2 := x*x + y*y
			if d2 >= h*h {
				continue
			}
			u := c*float64(x) + s*float64(y)
			w := c*float64(y) - s*float64(x)
			ink := v.label.RGBAAt(h+int(math.Floor(u)), h+int(math.Floor(w)))
			switch {
			case d2 <= 4:
				ink = color.RGBA{10, 10, 12, 255}
			case d2 <= 10 || (w < -18 && math.Abs(u) < 1.5):
				ink = color.RGBA{252, 235, 190, 255}
			}
			dst.SetRGBA(sleeveX+x, cy+y, ink)
		}
	}
}
