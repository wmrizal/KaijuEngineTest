package game_host

import (
	"log/slog"
	"math"

	"game/world"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

const (
	soundWood        = "footstep_wood.wav"
	soundGrass       = "footstep_grass.wav"
	musicLoop        = "music_strudel_loop.wav"
	stepPeriod       = 0.4 // seconds between footsteps
	pxToUnit         = 1.0 / 32.0
	camDistance      = 18.0
	camElevDeg       = 30.0 // 30 degrees gives the 2:1 isometric diamond of the 2D version
	dialogueDuration = 4.0
	bubbleWidth      = 140
	bubbleHeight     = 32
)

type screen int

const (
	screenStart screen = iota
	screenPlaying
	screenEnd
)

// GameHost is the game mediator created by the bootstrap (see game.go).
type GameHost struct {
	host *engine.Host

	matBasic       *rendering.Material
	matTransparent *rendering.Material
	tex            *rendering.Texture
	cube, sphere   *rendering.Mesh

	player        world.Player
	npc           world.NPC
	screen        screen
	maps          [2]*engine.Entity
	playerRoot    *engine.Entity
	model         *engine.Entity
	npcRoot       *engine.Entity
	npcModel      *engine.Entity
	legs, arms    [2]*engine.Entity
	stepTimer     float64
	dialogueTimer float64

	ui                           *ui.Manager
	titleLabel, promptLabel      *ui.Label
	hintLabel                    *ui.Label
	dialogueLabel                *ui.Label
	dialogueBubble, dialogueTail *ui.Panel
	uiTitle, uiPrompt            string
	uiHint                       string
	uiDirty                      bool
}

func NewGameHost(host *engine.Host) *GameHost {
	return &GameHost{host: host, player: world.NewPlayer(), npc: world.NewNPC()}
}

// MainLoaded is called once the (optional) entry stage has been loaded. The
// scene here is built in code, so it works with an empty stage too.
func (g *GameHost) MainLoaded(host *engine.Host, _ stages.LoadResult) {
	g.host = host
	host.SetSwapChainClearColor(matrix.NewColor(10.0/255, 10.0/255, 20.0/255, 1))

	var err error
	if g.matBasic, err = host.MaterialCache().Material(assets.MaterialDefinitionBasic); err != nil {
		slog.Error("basic material missing", "error", err)
		host.Close()
		return
	}
	if g.matTransparent, err = host.MaterialCache().Material(assets.MaterialDefinitionBasicTransparent); err != nil {
		slog.Error("basic transparent material missing", "error", err)
		host.Close()
		return
	}
	if g.tex, err = host.TextureCache().Texture(assets.TextureSquare, textures.TextureFilterLinear); err != nil {
		slog.Error("square texture missing", "error", err)
		host.Close()
		return
	}
	g.cube = rendering.NewMeshCube(host.MeshCache())
	g.sphere = rendering.NewMeshSphere(host.MeshCache(), 0.5, 16, 16)

	lightEntity := engine.NewEntity(host.WorkGroup())
	light := rendering.NewLight(host.Window.GpuInstance.PrimaryDevice(),
		host.AssetDatabase(), host.MaterialCache(), rendering.LightTypeDirectional)
	light.SetDirection(matrix.NewVec3(-0.4, -1.0, -0.3).Normal())
	host.Lighting().Lights.Add(&lightEntity.Transform, light)

	g.buildWoodMap()
	g.buildGrassMap()
	g.buildPlayer()
	g.buildNPC()
	g.setupUI()
	g.setupAudio()
	g.setScreen(screenStart)

	updateId := host.Updater.AddUpdate(g.update)
	g.playerRoot.OnDestroy.Add(func() {
		host.Updater.RemoveUpdate(&updateId)
	})
}

func rgb(r, g, b uint8) matrix.Color {
	return matrix.NewColor(float32(r)/255, float32(g)/255, float32(b)/255, 1)
}

func u(px float64) matrix.Float { return matrix.Float(px * pxToUnit) }

// addBox creates a drawable entity using a unit mesh. pos is parent-local and
// size is in world units.
func (g *GameHost) addBox(parent *engine.Entity, mesh *rendering.Mesh, mat *rendering.Material,
	pos, size matrix.Vec3, col matrix.Color) *engine.Entity {
	e := engine.NewEntity(g.host.WorkGroup())
	if parent != nil {
		e.SetParent(parent)
	}
	e.Transform.SetLocalPosition(pos)
	e.Transform.SetScale(size)

	sd := shader_data_registry.Create("basic")
	sd.(*shader_data_registry.ShaderDataStandard).Color = col
	g.host.Drawings.AddDrawing(rendering.Drawing{
		Material:   mat.CreateInstance([]*rendering.Texture{g.tex}),
		Mesh:       mesh,
		ShaderData: sd,
		Transform:  &e.Transform,
		ViewCuller: &g.host.Cameras.Primary,
	})
	// Drawings are not hidden by their entity, so mirror the active state.
	e.OnActivate.Add(sd.Activate)
	e.OnDeactivate.Add(sd.Deactivate)
	e.OnDestroy.Add(sd.Destroy)
	return e
}

func (g *GameHost) box(parent *engine.Entity, pos, size matrix.Vec3, col matrix.Color) *engine.Entity {
	return g.addBox(parent, g.cube, g.matBasic, pos, size, col)
}

func (g *GameHost) buildWoodMap() {
	root := engine.NewEntity(g.host.WorkGroup())
	g.maps[world.MapWood] = root
	woods := []matrix.Color{rgb(150, 105, 62), rgb(140, 96, 55), rgb(160, 114, 70), rgb(133, 90, 52)}
	for x := 0; x < world.FloorSize; x++ {
		for y := 0; y < world.FloorSize; y++ {
			g.box(root, matrix.NewVec3(matrix.Float(x)+0.5, -0.05, matrix.Float(y)+0.5),
				matrix.NewVec3(1, 0.1, 1), woods[(x*7+y*3)%len(woods)])
		}
	}
	g.buildDoor(root, world.FloorSize)
}

func (g *GameHost) buildGrassMap() {
	root := engine.NewEntity(g.host.WorkGroup())
	g.maps[world.MapGrass] = root
	greens := []matrix.Color{rgb(88, 158, 70), rgb(80, 148, 64), rgb(96, 168, 76), rgb(74, 140, 60)}
	const patch = 3 // grass is built from patch x patch tiles to keep the entity count low
	for x := 0; x < world.GrassSize/patch; x++ {
		for y := 0; y < world.GrassSize/patch; y++ {
			g.box(root, matrix.NewVec3(matrix.Float(x*patch)+patch/2.0, -0.05, matrix.Float(y*patch)+patch/2.0),
				matrix.NewVec3(patch, 0.1, patch), greens[(x*7+y*3)%len(greens)])
		}
	}
	g.buildDoor(root, 0)
}

// buildDoor places a door on the map edge x=edgeX spanning DoorFrom..DoorTo along y.
func (g *GameHost) buildDoor(root *engine.Entity, edgeX float64) {
	const heightPx = 56.0
	span := world.DoorTo - world.DoorFrom
	mid := (world.DoorFrom + world.DoorTo) / 2
	g.box(root, matrix.NewVec3(matrix.Float(edgeX), u(heightPx/2+2), matrix.Float(mid)),
		matrix.NewVec3(0.16, u(heightPx+4), matrix.Float(span)+0.25), rgb(70, 45, 25))
	g.box(root, matrix.NewVec3(matrix.Float(edgeX), u(heightPx/2), matrix.Float(mid)),
		matrix.NewVec3(0.22, u(heightPx), matrix.Float(span)), rgb(110, 70, 35))
	g.addBox(root, g.sphere, g.matBasic,
		matrix.NewVec3(matrix.Float(edgeX)+0.12, u(heightPx/2), matrix.Float(mid)+0.25),
		matrix.NewVec3(0.16, 0.16, 0.16), rgb(230, 200, 80))
}

// pivot is an empty entity used to rotate limbs about a joint.
func (g *GameHost) pivot(parent *engine.Entity, pos matrix.Vec3) *engine.Entity {
	e := engine.NewEntity(g.host.WorkGroup())
	e.SetParent(parent)
	e.Transform.SetLocalPosition(pos)
	return e
}

func (g *GameHost) buildPlayer() {
	skin, shirt, pants := rgb(238, 190, 150), rgb(60, 110, 200), rgb(50, 55, 80)
	hair, boots, eye := rgb(60, 38, 24), rgb(35, 28, 25), rgb(25, 20, 20)

	g.playerRoot = engine.NewEntity(g.host.WorkGroup())
	g.addBox(g.playerRoot, g.cube, g.matTransparent, matrix.NewVec3(0, 0.02, 0),
		matrix.NewVec3(0.9, 0.01, 0.5), matrix.NewColor(0, 0, 0, 0.3))
	g.model = g.pivot(g.playerRoot, matrix.Vec3Zero())

	for i, side := range []float64{-1, 1} {
		leg := g.pivot(g.model, matrix.NewVec3(u(side*3.2), u(16), 0))
		g.box(leg, matrix.NewVec3(0, u(-7), 0), matrix.NewVec3(u(5), u(14), u(5)), pants)
		g.box(leg, matrix.NewVec3(0, u(-14.5), u(1)), matrix.NewVec3(u(6), u(3), u(7)), boots)
		g.legs[i] = leg
		arm := g.pivot(g.model, matrix.NewVec3(u(side*9), u(32), 0))
		g.box(arm, matrix.NewVec3(0, u(-6.5), 0), matrix.NewVec3(u(4), u(13), u(4)), skin)
		g.arms[i] = arm
	}
	g.box(g.model, matrix.NewVec3(0, u(24.5), 0), matrix.NewVec3(u(14), u(19), u(7)), shirt)
	g.addBox(g.model, g.sphere, g.matBasic, matrix.NewVec3(0, u(41), 0), matrix.NewVec3(u(14), u(14), u(14)), skin)
	g.box(g.model, matrix.NewVec3(0, u(46.5), 0), matrix.NewVec3(u(15), u(5), u(15)), hair)
	g.box(g.model, matrix.NewVec3(0, u(41), u(-5)), matrix.NewVec3(u(14), u(10), u(3)), hair)
	g.box(g.model, matrix.NewVec3(u(-3), u(41), u(7)), matrix.NewVec3(u(2), u(2), u(1)), eye)
	g.box(g.model, matrix.NewVec3(u(3), u(41), u(7)), matrix.NewVec3(u(2), u(2), u(1)), eye)
}

func (g *GameHost) buildNPC() {
	g.npcRoot = g.pivot(g.maps[world.MapWood], matrix.Vec3Zero())
	g.addBox(g.npcRoot, g.cube, g.matTransparent, matrix.NewVec3(0, 0.02, 0),
		matrix.NewVec3(0.9, 0.01, 0.5), matrix.NewColor(0, 0, 0, 0.3))
	g.npcModel = g.pivot(g.npcRoot, matrix.Vec3Zero())
	skin, shirt, pants := rgb(220, 170, 130), rgb(175, 65, 65), rgb(65, 50, 45)
	for _, side := range []float64{-1, 1} {
		g.box(g.npcModel, matrix.NewVec3(u(side*3.2), u(9), 0), matrix.NewVec3(u(5), u(14), u(5)), pants)
		g.box(g.npcModel, matrix.NewVec3(u(side*9), u(25.5), 0), matrix.NewVec3(u(4), u(13), u(4)), skin)
		g.box(g.npcModel, matrix.NewVec3(u(side*3), u(41), u(7)), matrix.NewVec3(u(2), u(2), u(1)), rgb(25, 20, 20))
	}
	g.box(g.npcModel, matrix.NewVec3(0, u(24.5), 0), matrix.NewVec3(u(14), u(19), u(7)), shirt)
	g.addBox(g.npcModel, g.sphere, g.matBasic, matrix.NewVec3(0, u(41), 0), matrix.NewVec3(u(14), u(14), u(14)), skin)
	g.box(g.npcModel, matrix.NewVec3(0, u(46.5), 0), matrix.NewVec3(u(15), u(5), u(15)), rgb(35, 30, 25))
	g.applyNPC()
}

func (g *GameHost) applyNPC() {
	g.npcRoot.Transform.SetLocalPosition(matrix.NewVec3(matrix.Float(g.npc.X), 0, matrix.Float(g.npc.Y)))
	g.npcModel.Transform.SetRotation(matrix.NewVec3(0, matrix.Float(g.npc.Yaw), 0))
}

func (g *GameHost) setupUI() {
	g.ui = &ui.Manager{}
	g.ui.Init(g.host)
	mk := func(size float32) *ui.Label {
		l := g.ui.Add().ToLabel()
		l.Init("")
		l.SetFontSize(size)
		l.SetColor(matrix.ColorWhite())
		l.SetBGColor(matrix.ColorTransparent())
		l.SetJustify(rendering.FontJustifyCenter)
		layout := l.Base().Layout()
		layout.SetPositioning(ui.PositioningAbsolute)
		layout.SetZ(5)
		return l
	}
	g.titleLabel, g.promptLabel, g.hintLabel = mk(26), mk(18), mk(16)
	g.hintLabel.SetJustify(rendering.FontJustifyLeft)
}

func (g *GameHost) setupDialogue() {
	g.dialogueLabel = g.ui.Add().ToLabel()
	g.dialogueLabel.Init("")
	g.dialogueLabel.SetFontSize(18)
	g.dialogueLabel.SetColor(matrix.ColorWhite())
	g.dialogueLabel.SetJustify(rendering.FontJustifyCenter)
	g.dialogueLabel.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	g.dialogueLabel.SetText("Hello, world!")
	g.dialogueLabel.SetWidthAutoHeight(bubbleWidth)
	bubbleColor := rgb(20, 20, 30)
	g.dialogueLabel.SetBGColor(bubbleColor)
	g.dialogueLabel.Base().Layout().SetZ(6)
	g.dialogueBubble = g.ui.Add().ToPanel()
	g.dialogueBubble.Init(g.tex, ui.ElementTypePanel)
	g.dialogueBubble.SetBorderRadius(8, 8, 8, 8)
	g.dialogueBubble.DontFitContent()
	g.dialogueTail = g.ui.Add().ToPanel()
	g.dialogueTail.Init(g.tex, ui.ElementTypePanel)
	g.dialogueTail.DontFitContent()
	for _, panel := range []*ui.Panel{g.dialogueBubble, g.dialogueTail} {
		panel.AllowClickThrough()
		panel.Base().Layout().SetPositioning(ui.PositioningAbsolute)
		panel.Base().Layout().SetZ(5)
	}
	g.dialogueBubble.Base().Layout().Scale(bubbleWidth, bubbleHeight)
	g.dialogueTail.Base().Layout().Scale(8, 8)
	// Set colors after layout so the initial layout is not masked by color dirtiness.
	g.dialogueBubble.SetColor(bubbleColor)
	g.dialogueTail.SetColor(bubbleColor)
}

func (g *GameHost) setupAudio() {
	audio, adb := g.host.Audio(), g.host.AssetDatabase()
	for _, key := range []string{soundWood, soundGrass} {
		if _, err := audio.LoadSound(adb, key); err != nil {
			slog.Error("failed to load sound", "key", key, "error", err)
		}
	}
	if _, err := audio.LoadMusic(adb, musicLoop); err != nil {
		slog.Error("failed to load music", "key", musicLoop, "error", err)
		return
	}
	audio.SetMusicVolume(0.6)
	audio.PlayMusic(musicLoop)
}

func (g *GameHost) setScreen(s screen) {
	g.screen = s
	switch s {
	case screenStart:
		g.setText("KaijuEngine", "Press any key to start", "")
	case screenPlaying:
		g.dialogueTimer = dialogueDuration
		g.setText("", "", "WASD: move    SPACE: end    ESC: exit")
	case screenEnd:
		g.setText("Game Over", "Thanks for playing!", "")
	}
	g.setWorldVisible(s == screenPlaying)
}

func (g *GameHost) setText(title, prompt, hint string) {
	g.uiTitle, g.uiPrompt, g.uiHint, g.uiDirty = title, prompt, hint, true
}

func (g *GameHost) setWorldVisible(visible bool) {
	g.playerRoot.SetActive(visible)
	g.maps[world.MapWood].SetActive(visible && g.player.Map == world.MapWood)
	g.maps[world.MapGrass].SetActive(visible && g.player.Map == world.MapGrass)
}

func (g *GameHost) showMap(m world.MapID) {
	g.maps[world.MapWood].SetActive(m == world.MapWood)
	g.maps[world.MapGrass].SetActive(m == world.MapGrass)
}

// updateUI runs after the UI manager has finished updating for the frame.
func (g *GameHost) updateUI() {
	if g.uiDirty {
		g.uiDirty = false
		w, h := float32(g.host.Window.Width()), float32(g.host.Window.Height())
		place := func(l *ui.Label, text string, x, y, width, height float32) {
			l.SetText(text)
			layout := l.Base().Layout()
			layout.SetOffset(x, y)
			layout.Scale(width, height)
		}
		place(g.titleLabel, g.uiTitle, 0, h/2-60, w, 40)
		place(g.promptLabel, g.uiPrompt, 0, h/2, w, 30)
		place(g.hintLabel, g.uiHint, 20, h-40, w-40, 24)
	}
	visible := g.screen == screenPlaying && g.dialogueTimer > 0
	var projected matrix.Vec3
	if visible {
		cam := g.host.PrimaryCamera()
		projected, visible = matrix.Mat4ToScreenSpace(
			matrix.NewVec3(matrix.Float(g.player.X), u(52), matrix.Float(g.player.Y)),
			cam.View(), cam.Projection(), cam.Viewport())
	}
	if g.dialogueBubble == nil {
		if !visible {
			return
		}
		g.setupDialogue()
	}
	g.dialogueLabel.Base().SetVisibility(visible)
	g.dialogueBubble.Base().SetVisibility(visible)
	g.dialogueTail.Base().SetVisibility(visible)
	if !visible {
		return
	}
	x := max(0, min(float32(g.host.Window.Width())-bubbleWidth, float32(projected.X())-bubbleWidth/2))
	y := float32(projected.Y()) - bubbleHeight - 12
	g.dialogueBubble.Base().Layout().SetOffset(x, y)
	labelHeight := g.dialogueLabel.Base().Layout().PixelSize().Y()
	g.dialogueLabel.Base().Layout().SetOffset(x, y+(bubbleHeight-labelHeight)/2)
	g.dialogueTail.Base().Layout().SetOffset(float32(projected.X())-4, y+bubbleHeight)
}

func (g *GameHost) axis(neg, pos hid.KeyboardKey) float64 {
	kb := &g.host.Window.Keyboard
	v := 0.0
	if kb.KeyHeld(neg) || kb.KeyDown(neg) {
		v--
	}
	if kb.KeyHeld(pos) || kb.KeyDown(pos) {
		v++
	}
	return v
}

func (g *GameHost) anyInput() bool {
	kb, mouse := &g.host.Window.Keyboard, &g.host.Window.Mouse
	for k := 1; k < hid.KeyboardKeyMaximum; k++ {
		if kb.KeyDown(hid.KeyboardKey(k)) {
			return true
		}
	}
	return mouse.Pressed(hid.MouseButtonLeft) || mouse.Pressed(hid.MouseButtonRight) ||
		mouse.Pressed(hid.MouseButtonMiddle)
}

func (g *GameHost) update(deltaTime float64) {
	defer g.updateUI()
	kb := &g.host.Window.Keyboard
	if kb.KeyDown(hid.KeyboardKeyEscape) {
		g.host.Close()
		return
	}
	switch g.screen {
	case screenStart:
		if g.anyInput() {
			g.setScreen(screenPlaying)
			g.applyPlayer()
			g.updateCamera()
		}
		return
	case screenEnd:
		return
	}
	if kb.KeyDown(hid.KeyboardKeySpace) {
		g.setScreen(screenEnd)
		return
	}
	g.dialogueTimer = math.Max(0, g.dialogueTimer-deltaTime)

	ix := g.axis(hid.KeyboardKeyA, hid.KeyboardKeyD)
	iy := g.axis(hid.KeyboardKeyW, hid.KeyboardKeyS)
	if g.player.StepWithNPC(ix, iy, deltaTime, &g.npc) {
		g.showMap(g.player.Map)
	}
	g.npc.Step(g.player, deltaTime)
	g.applyNPC()
	g.updateFootsteps(deltaTime)
	g.applyPlayer()
	g.updateCamera()
}

func (g *GameHost) updateFootsteps(dt float64) {
	if !g.player.Moving {
		g.stepTimer = 0
		return
	}
	g.stepTimer -= dt
	if g.stepTimer > 0 {
		return
	}
	g.stepTimer = stepPeriod
	key := soundWood
	if g.player.Map == world.MapGrass {
		key = soundGrass
	}
	g.host.Audio().PlaySound(key)
}

func (g *GameHost) applyPlayer() {
	p := &g.player
	g.playerRoot.Transform.SetPosition(matrix.NewVec3(matrix.Float(p.X), 0, matrix.Float(p.Y)))
	g.model.Transform.SetRotation(matrix.NewVec3(0, matrix.Float(p.Facing.Yaw()), 0))

	swing, bob := 0.0, 0.0
	if p.Moving {
		swing = math.Sin(p.WalkPhase) * 35
		bob = math.Abs(math.Cos(p.WalkPhase)) * 2
	}
	g.model.Transform.SetLocalPosition(matrix.NewVec3(0, u(bob), 0))
	g.legs[0].Transform.SetRotation(matrix.NewVec3(matrix.Float(swing), 0, 0))
	g.legs[1].Transform.SetRotation(matrix.NewVec3(matrix.Float(-swing), 0, 0))
	g.arms[0].Transform.SetRotation(matrix.NewVec3(matrix.Float(-swing), 0, 0))
	g.arms[1].Transform.SetRotation(matrix.NewVec3(matrix.Float(swing), 0, 0))
}

// updateCamera keeps the 30 degree isometric view. The wooden room stays
// fixed, the open grass field follows the player.
func (g *GameHost) updateCamera() {
	cam, ok := g.host.Cameras.Primary.Camera.(*cameras.StandardCamera)
	if !ok {
		return
	}
	tx, tz := float64(world.FloorSize)/2, float64(world.FloorSize)/2
	if g.player.Map == world.MapGrass {
		tx, tz = g.player.X, g.player.Y
	}
	elev := camElevDeg * math.Pi / 180
	horiz := camDistance * math.Cos(elev) / math.Sqrt2
	height := camDistance * math.Sin(elev)
	cam.SetFOV(30)
	cam.SetPositionAndLookAt(
		matrix.NewVec3(matrix.Float(tx+horiz), matrix.Float(height), matrix.Float(tz+horiz)),
		matrix.NewVec3(matrix.Float(tx), 0.8, matrix.Float(tz)))
}
