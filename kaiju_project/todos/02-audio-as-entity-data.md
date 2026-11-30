# TODO 2: Drive audio from stage entities

Do TODO 1 first.

## Problem
`setupAudio` in `src/game_host/game_host.go` loads sounds and starts the music
loop in code. The engine provides `kaiju/engine_entity_data/engine_entity_data_audio`
so audio can be attached to a stage entity and edited in the editor.

## Steps
1. Read `kaiju/engine_entity_data/engine_entity_data_audio` to see its fields
   and how it plays music/sounds.
2. In the editor, add an entity (e.g. "Music") to the stage and attach the audio
   entity data using `music_strudel_loop.wav`. Save the stage.
3. Remove the music loading/playing from `setupAudio`. Keep footsteps in code
   (they are triggered by gameplay), or attach them to the Player entity if the
   entity data supports triggered sounds.
4. Check `src/entity_data_binding_init.go` already imports the audio package
   (it does) and that the game still starts.

## Done when
- Music plays from the stage entity, not from Go code.
- Footsteps still play on both maps.
