# TODO 3: Light and camera as stage entities

## Problem
The directional light and the isometric camera are created/positioned only in
code (`MainLoaded` and `updateCamera` in `src/game_host/game_host.go`). The
engine has `engine_entity_data_light` and `engine_entity_data_camera` for
placing them in the stage.

## Steps
1. Read both packages under `kaiju/engine_entity_data/` for their fields.
2. In the editor add a "Sun" entity with the light data (directional,
   direction about (-0.4, -1.0, -0.3) normalised) and a "Camera" entity with the
   camera data (FOV 30). Save the stage.
3. Remove the code-created light from `MainLoaded`.
4. Keep `updateCamera` in code for following the player on the grass map, but
   take the distance/elevation defaults from the stage camera entity if
   practical (look it up by name like `bindStage` does).
5. Verify the view still matches the 30 degree isometric look on both maps.

## Done when
- The light and camera are visible and editable in the editor.
- The game looks the same as before.
