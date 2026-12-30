package main

import (
	"bytes"
	"image/color"
	"math"
	"testing"
	"time"
)

func TestSleeveMotion(t *testing.T) {
	var v vinylSleeve
	now := time.Unix(100, 0)
	step := func(n int, playing bool) {
		for i := 0; i < n; i++ {
			now = now.Add(50 * time.Millisecond)
			v.advance(now, playing)
		}
	}
	step(12, true)
	if v.open != 1 || v.speed != 1 {
		t.Fatal("record did not reach full travel and speed")
	}
	start := v.angle
	step(18, true)
	if math.Abs(v.angle-start-math.Pi) > 1e-6 {
		t.Fatal("expected half a revolution in 900 ms")
	}
	step(10, false)
	stop := v.angle
	step(5, false)
	if v.angle != stop || v.speed != 0 {
		t.Fatal("record did not coast to a stop")
	}
}

func TestSleeveBounds(t *testing.T) {
	app := createApp()
	app.CurrentScreen = ScreenNowPlaying
	app.Playing = &NowPlaying{Track: &Track{}, State: StatePlaying}
	app.NowPlayingBG = createApp().FB
	bg := app.NowPlayingBG
	for y := COVER_CENTER_Y; y < sleeveEdge; y++ {
		for x := COVER_CENTER_X; x < COVER_CENTER_X+COVER_CENTER_SIZE; x++ {
			bg.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 80, 255})
		}
	}
	copy(app.FB.Pix, bg.Pix)
	before := bytes.Clone(bg.Pix)
	now := time.Unix(100, 0)
	app.drawSleeve(now, true)
	for i := 1; i <= 12; i++ {
		app.drawSleeve(now.Add(time.Duration(i)*50*time.Millisecond), false)
	}
	if !bytes.Equal(bg.Pix, before) || bytes.Equal(app.FB.Pix, before) {
		t.Fatal("expected a visible record and an intact background")
	}
	for y := 0; y < SCREEN_HEIGHT; y++ {
		for x := 0; x < SCREEN_WIDTH; x++ {
			if y < sleeveEdge || y >= PROGRESS_REGION_Y0 || x >= 215 {
				if app.FB.RGBAAt(x, y) != bg.RGBAAt(x, y) {
					t.Fatalf("unexpected drawing at %d,%d", x, y)
				}
			}
		}
	}
	still := bytes.Clone(app.FB.Pix)
	app.Locked = true
	app.drawSleeve(now.Add(time.Second), false)
	app.Locked = false
	app.OverlayVisible = true
	app.drawSleeve(now.Add(2*time.Second), false)
	app.OverlayVisible = false
	app.CurrentScreen = ScreenMenu
	app.drawSleeve(now.Add(3*time.Second), false)
	if !bytes.Equal(app.FB.Pix, still) {
		t.Fatal("animation continued outside Now Playing")
	}
}
