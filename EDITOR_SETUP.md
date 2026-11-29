# Kaiju Editor Setup

## Quick Start

### Using VS Code Workspace (Recommended)
Open the `KaijuEngine.code-workspace` file in VS Code for a multi-folder workspace that includes:
- **KaijuEngine (Go)** - Main engine source
- **Kaiju Editor (Go)** - Editor application source (`kaiju_project/kaiju`)
- **Kaiju Game Source** - Game project code (`kaiju_project/src`)

This workspace provides:
- Unified symbol search and navigation across all three projects
- Shared editor settings and Go tooling configuration
- Preconfigured debug launches for both Engine and Editor

### Running the Editor

#### Option 1: Compiled Executable
```bash
./bin/kaiju.exe
```

#### Option 2: Build from Source
```bash
cd kaiju_project/kaiju
go build -o ../../bin/kaiju.exe
```

#### Option 3: Debug in VS Code
1. Open `KaijuEngine.code-workspace` in VS Code
2. Go to Run & Debug (Ctrl+Shift+D)
3. Select "Launch Kaiju Editor" and press F5

## Directory Structure

```
D:/repos/KaijuEngine/
├── bin/                           # Compiled editor executable
│   ├── kaiju.exe
│   ├── libgcc_s_seh-1.dll
│   ├── libstdc++-6.dll
│   └── libwinpthread-1.dll
├── kaiju_project/
│   ├── kaiju/                     # Editor source code
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── ...
│   └── src/                       # Game project
├── KaijuEngine.code-workspace     # VS Code multi-folder workspace
├── EDITOR_SETUP.md               # This file
└── ...
```

## Editing the Editor

To modify the Kaiju editor:

1. **Open the workspace**: `File → Open Workspace from File → KaijuEngine.code-workspace`
2. **Navigate to editor sources**: Switch to the "Kaiju Editor (Go)" folder in VS Code's Explorer
3. **Edit files** in `kaiju_project/kaiju/`
4. **Build**: `cd kaiju_project/kaiju && go build -o ../../bin/kaiju.exe`
5. **Run**: Execute `./bin/kaiju.exe` or use the Debug launcher

## Notes

- The editor executable in `bin/` includes necessary Windows runtime libraries (libgcc, libstdc++, libwinpthread)
- Both engine and editor are Go projects; ensure you have Go 1.18+ installed
- The workspace can be extended to include other related projects as needed
