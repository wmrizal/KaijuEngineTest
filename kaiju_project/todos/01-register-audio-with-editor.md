# TODO 1: Register audio with the editor

## Problem
`footstep_wood.wav`, `footstep_grass.wav` and `music_strudel_loop.wav` sit in
`database/content/audio/sound/`, but `database/config/audio/` has no matching
config entries. The editor content browser most likely uses the config JSON
(like `database/config/stage/<id>.json`), so the sounds are probably not
visible or manageable in the editor.

## Steps
1. Open the project in `bin\kaiju.exe`.
2. Import the three `.wav` files through the editor's content browser
   (sound for the two footsteps, music for the loop).
3. Confirm the editor wrote entries under `database/config/audio/` and that the
   content ids/file names still match the keys used in
   `src/game_host/game_host.go` (`soundWood`, `soundGrass`, `musicLoop`).
   If the ids changed, update those constants.
4. Remove the duplicate raw files if the import copied them under new ids.

## Done when
- The sounds appear in the editor content browser.
- `go run -tags=debug .\src` (from `kaiju_project`) still plays footsteps and music.
