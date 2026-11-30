# TODO 4: Move the UI to HTML/CSS markup

## Problem
The title, prompt, hint, stamina bar and dialogue bubble are built with the
`ui.Manager` API in `src/game_host/game_host.go` (`setupUI`, `setupDialogue`,
`updateStamina`, `updateUI`). `database/content/ui/html` and `css` are empty;
the engine's standard is markup the editor can preview.

## Steps
1. Look at how the engine loads markup (`kaiju/engine/ui/markup`) and any
   sample documents.
2. Create the HTML/CSS through the editor so it gets a config entry, covering
   the start/end screens, the hint line, the stamina bar and the dialogue
   bubble.
3. Load the document in `MainLoaded` and replace the manually built labels and
   panels. Keep the screen-space dialogue positioning (it projects the player's
   head position) by setting the bubble's offset on the loaded element.
4. Update the stamina fill width/colour (red below `world.StaminaMinToRun`)
   through the element instead of `Panel`/`Label` fields.
5. Remove the unused fields and helpers.

## Done when
- All UI comes from the markup files and is previewable in the editor.
- Start screen, HUD, game-over screen and dialogue behave as before.
