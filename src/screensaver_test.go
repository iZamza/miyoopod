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
	for n, scene := range []string{driveScene, cabinScene} {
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
