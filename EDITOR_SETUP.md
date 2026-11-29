# Kaiju Editor Setup

## Editor

Open `KaijuEngine.code-workspace` in VS Code to browse the repository, local
Kaiju editor source, and game source. The workspace includes launch
configurations for the editor and game.

On Windows, run `bin\kaiju.exe` if the local editor executable is available,
then open the `kaiju_project` folder and use the editor to build and run the
game. The editor binary and its runtime DLLs are local files, not tracked by Git.

## Source setup

Source builds require Go 1.26 or newer, CGO, a C toolchain, and the graphics
prerequisites for Kaiju Engine. The Kaiju source tree at `kaiju_project\kaiju`
is ignored by Git and must be provided locally. The Go workspace file is also
ignored; if it is missing, create it from `kaiju_project`:

```powershell
go work init .\src .\kaiju
```

From `kaiju_project`, run the game with the debug asset database:

```powershell
go run -tags=debug .\src
```

To run the game project's tests:

```powershell
Set-Location .\src
go test ./...
```

In VS Code, select **Launch Kaiju Game** to debug the game or **Launch Kaiju
Editor** to debug the editor source. Rebuild the game after changing its code.
