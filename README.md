# KaijuEngine

A basic 2D game engine written in Go with Ebiten graphics support.

## Quick Start

### Build
```bash
go build -o KaijuEngine.exe
```

### Run
```bash
./KaijuEngine.exe
```

A window will appear showing:
- **An isometric wooden floor** made of empty plank tiles
- **A humanoid player character** with animated walking limbs
- **WASD keyboard movement** across the isometric floor
- **ESC keyboard exit**
- **FPS counter** in the top-left
- **Movement audio** reacting to player direction

## Features

✅ **Graphics Rendering** - Ebiten 2D graphics with shapes and colors  
✅ **Isometric Map** - Diamond-tiled wooden floor rendered in isometric projection  
✅ **Humanoid Character** - Simple animated player figure with walking limbs  
✅ **Game Loop** - 60 FPS target with delta time calculation  
✅ **Entity System** - Basic entity management  
✅ **Input Handling** - Window close and input management  
✅ **Movement Audio** - Procedural tones play while moving  
✅ **Background Music** - Loops an embedded tune authored with Strudel
✅ **Cross-Platform** - Builds on Windows, Linux, macOS  

## Project Structure

```
KaijuEngine/
├── main.go              # Entry point
├── go.mod/go.sum        # Dependencies (Ebiten, etc)
├── engine/              # Core game loop
│   └── engine.go
├── game/                # Game entities & state
│   └── state.go
├── rendering/           # Graphics with Ebiten
│   ├── renderer.go
│   └── isometric.go     # Isometric floor & humanoid drawing
└── input/               # Input management
    └── manager.go
└── sound/               # Movement tones and background music
    ├── assets/kaiju-strudel-loop.wav
    ├── background.go
    └── native_music.go
```

## Dependencies

- **Go 1.25+**
- **Ebiten v2** - 2D graphics and game framework
- **Vector drawing** - For shapes and primitives

The Strudel JavaScript runtime is used only during authoring. The game embeds the
exported WAV and uses Ebitengine audio at runtime. `NewNativeBackground` provides
a dependency-free Go synthesis alternative for comparison.

## Controls

- `W`: move up (screen-relative, toward the top of the isometric floor)
- `A`: move left
- `S`: move down (screen-relative, toward the bottom of the isometric floor)
- `D`: move right
- `SPACE`: end the demo
- `ESC`: exit the demo

## Next Steps

1. Add mouse and gamepad input
2. Add props and obstacles to the isometric floor
3. Implement collision detection
4. Replace the primitive-shape humanoid with sprite rendering
5. Create a simple game built on the isometric map

## Documentation

- [QUICKSTART.md](QUICKSTART.md) - 5-minute getting started guide
- [DEVGUIDE.md](DEVGUIDE.md) - Architecture and design patterns

## License

MIT

