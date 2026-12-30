# Vinyl Sleeve on Miyoo Mini Plus

This branch builds a replacement executable for MiyooPod 0.0.8 on OnionOS. The ZIP files under `releases/` still contain the original player.

## Install the preview

1. Start with a working MiyooPod 0.0.8 installation. Quit the app, shut down the handheld and back up `/App/MiyooPod/MiyooPod` from the SD card to your computer.
2. Open [Vinyl Sleeve builds](https://github.com/iZamza/miyoopod/actions/workflows/vinyl.yml). Sign in to GitHub and download **MiyooPod-Vinyl-Sleeve** from a successful run on `feat/vinyl-sleeve`.
3. Extract the archive and replace only the executable at `/App/MiyooPod/MiyooPod`. Keep your existing launcher, assets, libraries and music. Eject the card safely.

## Try it

- Start a track. The record slides out beneath the artwork. The label spins at 33⅓ RPM.
- Press **A** to pause or resume. The label slows to a stop and spins up again.
- Press **Y** in Now Playing to switch between Vinyl Sleeve and Classic. This choice lasts until you quit the app.
- Try **L/R** to change tracks, a track without embedded art, and a lock/unlock cycle. Check for audio dropouts and overlap with the controls or progress bar.

To roll back, quit and restore the original executable from your backup. The built-in updater can also replace this preview with a standard release.
