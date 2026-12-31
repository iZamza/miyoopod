package main

import (
	"fmt"
	"image"
	"time"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

const (
	driveScene = "Night Drive"
	cabinScene = "Cozy Cabin"
	sceneH     = 192
)

// The main loop owns the animation. RunUI presents the separate buffer
// under the same lock as the sleeve, leaving the underlying screen intact.
type screenSaver struct {
	scene         string
	delay         int
	visible       bool
	preview       bool
	started, last time.Time
	frame         *image.RGBA
	canvas        *pixelScene
	lastTrack     *Track
	lastSecond    int
	lastDuration  int
}

func (s *screenSaver) configure(scene string, delay int) {
	if scene != driveScene && scene != cabinScene {
		scene = ""
	}
	switch delay {
	case 15, 30, 60, 120:
	default:
		delay = 30
	}
	s.scene, s.delay = scene, delay
}

func (app *MiyooPod) screenSaverMenu() *MenuItem {
	s := &app.saver
	menu := &MenuScreen{Title: "Screensaver"}
	changed := func() {
		menu.Built = false
		app.MenuBG = nil
		if err := app.saveSettings(); err != nil {
			app.showError("Could not save screensaver settings")
		}
	}
	menu.Builder = func() []*MenuItem {
		name := s.scene
		if name == "" {
			name = "Off"
		}
		return []*MenuItem{
			{Label: "Scene: " + name, Action: func() {
				switch s.scene {
				case driveScene:
					s.scene = cabinScene
				case cabinScene:
					s.scene = ""
				default:
					s.scene = driveScene
				}
				changed()
			}},
			{Label: fmt.Sprintf("Start after: %d sec", s.delay), Action: func() {
				if s.delay >= 120 {
					s.delay = 15
				} else {
					s.delay *= 2
				}
				changed()
			}},
			{Label: "Preview", Action: func() {
				app.LastKey = NONE
				s.preview = true
			}},
		}
	}
	return &MenuItem{Label: menu.Title, HasSubmenu: true, Submenu: menu}
}

func (app *MiyooPod) saverAllowed(now time.Time) bool {
	s := &app.saver
	if app.Locked || app.PowerButtonPressed || app.PowerExitWarning || app.OverlayVisible ||
		app.ShowingUpdatePrompt || app.SearchActive || app.SeekHeld || app.ErrorMessage != "" {
		return false
	}
	switch app.CurrentScreen {
	case ScreenMenu, ScreenNowPlaying, ScreenQueue, ScreenLyrics:
	default:
		return false
	}
	if s.preview {
		return true
	}
	return s.scene != "" && app.Playing != nil && app.Playing.Track != nil &&
		app.Playing.State == StatePlaying && app.LastKey == NONE &&
		now.Sub(app.LastActivityTime) >= time.Duration(s.delay)*time.Second
}

func (app *MiyooPod) dismissScreenSaver() bool {
	s := &app.saver
	if !s.visible && !s.preview {
		return false
	}
	app.sleeve.mu.Lock()
	s.visible, s.preview = false, false
	app.sleeve.mu.Unlock()
	app.triggerRefresh()
	return true
}

func (app *MiyooPod) pollScreenSaver(now time.Time) {
	s := &app.saver
	if !app.saverAllowed(now) {
		app.dismissScreenSaver()
		return
	}
	if s.visible && now.Sub(s.last) < 95*time.Millisecond {
		return
	}
	if !s.visible {
		s.started = now
	}
	s.last = now
	if s.canvas == nil {
		s.canvas = new(pixelScene)
		s.frame = image.NewRGBA(image.Rect(0, 0, SCREEN_WIDTH, SCREEN_HEIGHT))
	}
	elapsed := now.Sub(s.started).Seconds()
	if s.scene == cabinScene {
		s.canvas.cabin(elapsed)
	} else {
		s.canvas.drive(elapsed)
	}
	app.sleeve.mu.Lock()
	s.canvas.expand(s.frame)
	app.saverFooter()
	s.visible = true
	app.sleeve.mu.Unlock()
	app.triggerRefresh()
}

// Only redraw text when the track or the displayed time changes.
func (app *MiyooPod) saverFooter() {
	s := &app.saver
	var track *Track
	var pos, duration float64
	if p := app.Playing; p != nil {
		track, pos, duration = p.Track, p.Position, p.Duration
	}
	if s.visible && track == s.lastTrack && int(pos) == s.lastSecond && int(duration) == s.lastDuration {
		return
	}
	s.lastTrack, s.lastSecond, s.lastDuration = track, int(pos), int(duration)
	title, artist := "Now Playing", "No track selected"
	if track != nil {
		title, artist = track.Title, track.Artist
		if artist == "" {
			artist = track.Album
		}
	}
	accent := "#ff799a"
	if s.scene == cabinScene {
		accent = "#ffb05e"
	}
	dc := gg.NewContextForRGBA(s.frame)
	dc.SetHexColor("#101222")
	dc.DrawRectangle(0, 384, 640, 96)
	dc.Fill()
	dc.SetHexColor("#363547")
	dc.DrawRectangle(0, 384, 640, 4)
	dc.Fill()
	dc.SetHexColor(accent)
	if duration > 0 {
		dc.DrawRectangle(0, 384, 640*min(1.0, max(0.0, pos/duration)), 4)
		dc.Fill()
	}
	// A miniature record and two lines of type leave time stamps right-aligned.
	dc.DrawCircle(46, 434, 27)
	dc.Fill()
	dc.SetHexColor("#28243b")
	dc.DrawCircle(46, 434, 25)
	dc.Fill()
	dc.SetHexColor(accent)
	dc.DrawCircle(46, 434, 11)
	dc.Fill()
	dc.SetHexColor("#101222")
	dc.DrawCircle(46, 434, 3)
	dc.Fill()
	dc.SetHexColor("#fff6e8")
	dc.SetFontFace(app.FontTitle)
	dc.DrawString(saverText(title, app.FontTitle, 408), 91, 429)
	dc.SetHexColor(accent)
	dc.SetFontFace(app.FontArtist)
	dc.DrawString(saverText(artist, app.FontArtist, 408), 91, 462)
	dc.SetFontFace(app.FontTime)
	dc.SetHexColor("#fff6e8")
	dc.DrawStringAnchored(formatTime(pos), 618, 422, 1, 0.5)
	dc.SetHexColor("#aaa9c4")
	dc.DrawStringAnchored(formatTime(duration), 618, 453, 1, 0.5)
}

func saverText(text string, face font.Face, limit int) string {
	if font.MeasureString(face, text).Ceil() <= limit {
		return text
	}
	limit -= font.MeasureString(face, "...").Ceil()
	width := 0
	for i, r := range text {
		advance, _ := face.GlyphAdvance(r)
		width += advance.Ceil()
		if width > limit {
			return text[:i] + "..."
		}
	}
	return text
}
