# Dialogue bubble development note

The startup dialogue is implemented in
[`kaiju_project/src/game_host/game_host.go`](kaiju_project/src/game_host/game_host.go).
It is on-screen text only; there is no recorded voice or text-to-speech.

## Behavior

- Dismissing the start screen starts a four-second "Hello, world!" bubble.
- A rounded UI panel, small tail panel, and label follow the player by
  projecting a point above the character through the primary camera.
- The bubble is hidden when the timer expires, the game ends, or the point
  cannot be projected. Gameplay continues while it is visible.

## Rendering details

- The game update calls `updateUI` after the UI manager's update phase. Running
  layout changes concurrently with the UI manager caused visible flicker.
- The label uses `SetWidthAutoHeight`; repeatedly forcing its height conflicted
  with the label's automatic height calculation.
- Initialize the panels' layout before setting their colors. In the current UI
  dirty-state handling, a color change can otherwise mask the initial layout,
  leaving the panels misplaced until movement triggers another layout.
- The initial player and camera transforms are applied when entering the
  playing screen, before projecting the bubble.

## Verification

Build and run the game from the Kaiju editor. Start without moving and check
that the bubble appears above the character immediately, remains stable, follows
movement, and disappears after four seconds. The Kaiju project also builds and
its Go tests run from `kaiju_project/src` with `go test ./...`, provided the
local engine source and workspace are set up.
