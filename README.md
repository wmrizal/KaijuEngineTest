# KaijuEngine

This repository contains a game project built with Kaiju Engine. The game has
an isometric wooden room and grass field, an animated character, a collidable
NPC that follows the player and can be pushed slowly in the wooden room,
footsteps, background music, and a short dialogue bubble.

## Run

Open `kaiju_project` in the Kaiju editor and build/run the game. Controls:
press a key or mouse button to start, WASD to move, Space to end, and Escape
to exit.

The local editor executable, when available, is `bin\kaiju.exe`. See
[EDITOR_SETUP.md](EDITOR_SETUP.md) for editor and workspace setup.

## Project layout

- [`kaiju_project/src`](kaiju_project/src): game bootstrap, scene, and rules.
- [`kaiju_project/database`](kaiju_project/database): project assets and configuration.
- [`kaiju_project/PORTING.md`](kaiju_project/PORTING.md): project layout and implementation notes.
- [DIALOGUE_DEVELOPMENT.md](DIALOGUE_DEVELOPMENT.md): dialogue implementation and verification notes.

The Kaiju engine source in `kaiju_project/kaiju` and `go.work` are local,
ignored dependencies; see [EDITOR_SETUP.md](EDITOR_SETUP.md) before building
or testing from source.
