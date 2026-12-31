package main

import (
	"fmt"
	"image"
	"math/rand/v2"
	"time"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

const (
	driveScene = "Night Drive"
	cabinScene = "Cozy Cabin"
	lakeScene  = "Aurora Lake"
	oderScene  = "Wrocław"
	randomMode = "Random"
	sceneH     = 192
)

var saverScenes = [...]struct {
	name   string
	accent string
	draw   func(*pixelScene, float64)
}{
	{driveScene, "#ff799a", (*pixelScene).drive},
	{cabinScene, "#ffb05e", (*pixelScene).cabin},
	{lakeScene, "#56e4ce", (*pixelScene).aurora},
	{oderScene, "#ffba76", (*pixelScene).oder},
}

// The main loop owns the animation. RunUI presents the separate buffer
// under the same lock as the sleeve, leaving the underlying screen intact.
type screenSaver struct {
	scene         string // saved preference, including Random
	current       int    // actual scene on screen
	pickedFor     *Track
	order         []int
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
	if scene != randomMode && sceneIndex(scene) < 0 {
		scene = ""
	}
	switch delay {
	case 15, 30, 60, 120:
	default:
		delay = 30
	}
	if scene != s.scene {
		s.order, s.pickedFor = nil, nil
	}
	s.scene, s.delay = scene, delay
}

func sceneIndex(name string) int {
	for i, scene := range saverScenes {
		if scene.name == name {
			return i
		}
	}
	return -1
}

func (s *screenSaver) cycleScene() {
	next := sceneIndex(s.scene) + 1
	switch {
	case s.scene == randomMode:
		s.configure("", s.delay)
	case next == len(saverScenes):
		s.configure(randomMode, s.delay)
	default:
		s.configure(saverScenes[next].name, s.delay)
	}
}

// Deal a shuffled set of all scenes. At the boundary, swap out a repeat
// with any of the other entries. This never changes the playback queue.
func (s *screenSaver) selectScene(track *Track) {
	if s.scene != randomMode {
		s.current = max(0, sceneIndex(s.scene))
		return
	}
	if track == nil {
		return
	}
	last := s.pickedFor
	if last == track || (last != nil && track.Path != "" && last.Path == track.Path) {
		return
	}
	if len(s.order) == 0 {
		s.order = rand.Perm(len(saverScenes))
		if last != nil && s.order[0] == s.current && len(s.order) > 1 {
			i := 1 + rand.IntN(len(s.order)-1)
			s.order[0], s.order[i] = s.order[i], s.order[0]
		}
	}
	s.current, s.order = s.order[0], s.order[1:]
	s.pickedFor = track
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
				s.cycleScene()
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
		(s.visible || now.Sub(app.LastActivityTime) >= time.Duration(s.delay)*time.Second)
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
	var track *Track
	if app.Playing != nil {
		track = app.Playing.Track
	}
	previous := s.current
	s.selectScene(track)
	if !s.visible || previous != s.current {
		s.started = now
	}
	s.last = now
	if s.canvas == nil {
		s.canvas = new(pixelScene)
		s.frame = image.NewRGBA(image.Rect(0, 0, SCREEN_WIDTH, SCREEN_HEIGHT))
	}
	elapsed := now.Sub(s.started).Seconds()
	saverScenes[s.current].draw(s.canvas, elapsed)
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
	accent := saverScenes[s.current].accent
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
