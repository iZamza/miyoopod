# Vinyl Sleeve on Miyoo Mini Plus

This branch builds a replacement executable for MiyooPod 0.0.8 on OnionOS. The ZIP files under `releases/` still contain the original player.

## Install the preview

1. Start with a working MiyooPod 0.0.8 installation. Quit the app, shut down the handheld and back up `/App/MiyooPod/MiyooPod` from the SD card to your computer.
2. Open [Vinyl Sleeve builds](https://github.com/iZamza/miyoopod/actions/workflows/vinyl.yml). Sign in to GitHub and download **MiyooPod-Vinyl-Sleeve** from a successful run on `feat/vinyl-sleeve`.
3. Extract the archive and replace only the executable at `/App/MiyooPod/MiyooPod`. Keep your existing launcher, assets, libraries and music. Eject the card safely.

## Try Vinyl Sleeve

- Start a track. The record slides out beneath the artwork. The label spins at 33⅓ RPM.
- Press **A** to pause or resume. The label slows to a stop and spins up again.
- Press **Y** in Now Playing to switch between Vinyl Sleeve and Classic. This choice lasts until you quit the app.
- Try **L/R** to change tracks, a track without embedded art, and a lock/unlock cycle. Check for audio dropouts and overlap with the controls or progress bar.

## Screensavers

Open **Settings → Screensaver** and press **A** on a row to change it.

- **Scene** cycles through Off (default), Night Drive, Cozy Cabin, Aurora Lake, Wrocław and Random.
- **Random** deals all four scenes in shuffled order and avoids consecutive repeats, even between sets. Each different audio file gets a new scene. Pausing, seeking or repeating the same file keeps the current one. This setting does not enable music shuffle.
- While **Random** is visible during playback, tap **R** for the next track or **L** for the usual previous/restart action without closing the animation. After three seconds of playback, **L** restarts the current track. Press **B** to return to the player.
- **Start after** cycles through 15, 30 (default), 60 and 120 seconds of inactivity. Both preferences are saved.
- **Preview** starts immediately, even while paused. If the scene is Off, Preview shows Night Drive without enabling it.

Automatic playback of the animation requires a playing track. It works in menus, Now Playing, the queue and lyrics. Press a face button or the D-pad once to return to the previous screen. The first press only wakes the display. The screen lock still takes priority. For a desk display, set **Settings → Auto Screen Lock** to **Off**. The animation runs inside MiyooPod only.

## Rollback

To roll back, quit and restore the original executable from your backup. The built-in updater can also replace this preview with a standard release.
