package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unicode/utf8"

	"golang.org/x/image/font/basicfont"
)

func TestSaverIdleAndWake(t *testing.T) {
	now := time.Unix(100, 0)
	app := createApp()
	app.LastKey = NONE
	app.LastActivityTime = now.Add(-30 * time.Second)
	app.Playing = &NowPlaying{Track: &Track{Title: "Music"}, State: StatePlaying}
	app.FontTitle, app.FontArtist, app.FontTime = basicfont.Face7x13, basicfont.Face7x13, basicfont.Face7x13
	app.saver.configure("invalid", 0)
	if app.saverAllowed(now) || app.saver.delay != 30 {
		t.Fatal("invalid settings must fall back to Off and 30 seconds")
	}
	app.saver.configure(driveScene, 30)
	for _, screen := range []ScreenType{ScreenMenu, ScreenNowPlaying, ScreenQueue, ScreenLyrics} {
		app.CurrentScreen = screen
		if app.saverAllowed(now.Add(-time.Millisecond)) || !app.saverAllowed(now) {
			t.Fatal("incorrect idle threshold", screen)
		}
	}
	app.CurrentScreen = ScreenLibraryScan
	if app.saverAllowed(now) {
		t.Fatal("covered a scan")
	}
	app.CurrentScreen = ScreenNowPlaying
	app.pollScreenSaver(now)
	if !app.saver.visible || app.saver.frame == app.FB {
		t.Fatal("expected a separate screensaver buffer")
	}
	app.handleKey(Y)
	if app.saver.visible || app.sleeve.classic || app.Playing.State != StatePlaying {
		t.Fatal("wake key leaked to the player")
	}
	app.LastActivityTime = now.Add(-time.Minute)
	app.pollScreenSaver(now)
	app.Locked = true
	app.pollScreenSaver(now)
	if app.saver.visible {
		t.Fatal("covered the lock screen")
	}
	app.Locked = false
	app.Playing.State = StatePaused
	if app.saverAllowed(now) {
		t.Fatal("auto-started while paused")
	}
	app.saver.preview = true
	app.pollScreenSaver(now)
	if !app.saver.visible {
		t.Fatal("preview should also work while paused")
	}
	app.LastKey = RIGHT
	app.handleKey(RIGHT)
	if app.LastKey != NONE || app.CurrentScreen != ScreenNowPlaying {
		t.Fatal("wake key should not open the queue or repeat")
	}
	if !utf8.ValidString(saverText("Доброе утро", basicfont.Face7x13, 48)) {
		t.Fatal("invalid UTF-8 after truncation")
	}
}

func TestSaverScenes(t *testing.T) {
	app := createApp()
	app.FontTitle, app.FontArtist, app.FontTime = basicfont.Face7x13, basicfont.Face7x13, basicfont.Face7x13
	app.Playing = &NowPlaying{Track: &Track{Title: "After Hours", Artist: "Midnight Garden"}, State: StatePlaying, Duration: 226}
	app.LastKey = NONE
	now := time.Unix(100, 0)
	app.LastActivityTime = now.Add(-time.Minute)
	dir := os.Getenv("MIYOO_PREVIEWS")
	count := 3
	if dir != "" {
		if _, err := os.Stat("assets/ui_font.ttf"); err != nil {
			wd, _ := os.Getwd()
			defer os.Chdir(wd)
			if err := os.Chdir(".."); err != nil {
				t.Fatal(err)
			}
		}
		app.loadFonts()
		count = 60
	}
	var previous []byte
	for n, entry := range saverScenes {
		scene := entry.name
		app.saver.configure(scene, 30)
		app.dismissScreenSaver()
		for i := 0; i < count; i++ {
			app.Playing.Position = 82 + float64(i)/10
			app.pollScreenSaver(now.Add(time.Duration(i) * 100 * time.Millisecond))
			img := app.saver.frame
			if img == nil || img.Rect.Dx() != 640 || img.Rect.Dy() != 480 {
				t.Fatal("missing or invalid frame", scene)
			}
			top := img.Pix[:384*img.Stride]
			if i == 2 && bytes.Equal(previous, top) {
				t.Fatal("identical animation frames", scene, i)
			}
			if i == 0 {
				previous = append(previous[:0], top...)
			}
			if dir != "" {
				path := filepath.Join(dir, fmt.Sprintf("scene%d-%02d.png", n, i))
				file, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, img)
				if closeErr := file.Close(); err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			}
		}
	}
}

func TestSaverCycleAndRandomOrder(t *testing.T) {
	var s screenSaver
	s.configure("", 60)
	for _, want := range []string{driveScene, cabinScene, lakeScene, oderScene, randomMode, ""} {
		s.cycleScene()
		if s.scene != want || s.delay != 60 {
			t.Fatalf("expected %q and 60 seconds, got %q and %d", want, s.scene, s.delay)
		}
	}
	s.configure(randomMode, 15)
	prev := -1
	for round := 0; round < 40; round++ {
		seen := map[int]bool{}
		for i := range saverScenes {
			track := &Track{Path: fmt.Sprintf("/%d/%d.mp3", round, i)}
			s.selectScene(track)
			if seen[s.current] || prev == s.current || s.scene != randomMode {
				t.Fatal("duplicate scene or lost Random preference")
			}
			seen[s.current], prev = true, s.current
			s.selectScene(nil)
			s.selectScene(&Track{Path: track.Path})
			if s.current != prev || len(s.order) != len(saverScenes)-i-1 {
				t.Fatal("reloading the same file consumed another scene")
			}
		}
	}
}

func TestRandomDuringPlayback(t *testing.T) {
	app := createApp()
	app.LastKey = NONE
	app.FontTitle, app.FontArtist, app.FontTime = basicfont.Face7x13, basicfont.Face7x13, basicfont.Face7x13
	app.saver.configure(randomMode, 30)
	app.Playing = &NowPlaying{Track: &Track{Path: "a.mp3"}, State: StatePlaying}
	now := time.Unix(100, 0)
	app.LastActivityTime = now.Add(-time.Minute)
	app.pollScreenSaver(now)
	first := app.saver.current
	app.Playing.State = StatePaused
	app.pollScreenSaver(now.Add(time.Second))
	app.Playing.State = StatePlaying
	app.pollScreenSaver(now.Add(2 * time.Second))
	if !app.saver.visible || app.saver.current != first {
		t.Fatal("resuming the same track changed the scene")
	}
	now = now.Add(3 * time.Second)
	app.LastActivityTime = now
	app.Playing.Track = &Track{Path: "b.mp3"}
	app.pollScreenSaver(now)
	if !app.saver.visible || app.saver.current == first || app.saver.lastTrack != app.Playing.Track ||
		app.saver.started != now {
		t.Fatal("scene and footer must change together without waiting for idle")
	}
	app.handleKey(B)
	if app.saver.visible {
		t.Fatal("back should still dismiss Random")
	}
}
