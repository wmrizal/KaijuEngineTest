package game_host

import (
	"fmt"
	"log/slog"
	"math"

	"game/world"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine/ui/markup"
	"kaijuengine.com/engine/ui/markup/document"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
)

const (
	uiDocument       = "game_ui.html"
	soundWood        = "footstep_wood.wav"
	soundGrass       = "footstep_grass.wav"
	stepPeriod       = 0.4 // seconds between footsteps
	pxToUnit         = 1.0 / 32.0
	dialogueDuration = 4.0
	bubbleWidth      = 140
	staminaBarWidth  = 200
	staminaBarHeight = 14
	bubbleHeight     = 32
)

// stageKeys are the stage assets of each map, indexed by world.MapID.
var stageKeys = [2]string{
	world.MapWood:  "b88e1f3a-35b5-4fd4-995b-69595a24fc95",
	world.MapGrass: "f5ceacf3-4a2b-469c-bacd-cdd6f6934368",
}

type screen int

const (
	screenStart screen = iota
	screenPlaying
	screenEnd
)

// GameHost is the game mediator created by the bootstrap (see game.go).
type GameHost struct {
	host *engine.Host

	player        world.Player
	camYaw        float64 // degrees, direction the camera looks along the ground
	camPitch      float64 // degrees the camera is raised above the player
	npc           world.NPC
	screen        screen
	mapEntity     *engine.Entity
	stageRoots    []*engine.Entity
	loadedMap     world.MapID
	playerRoot    *engine.Entity
	model         *engine.Entity
	npcRoot       *engine.Entity
	npcModel      *engine.Entity
	camEntity     *engine.Entity
	legs, arms    [2]*engine.Entity
	npcLegs       [2]*engine.Entity
	npcArms       [2]*engine.Entity
	stepTimer     float64
	dialogueTimer float64

	ui                           *ui.Manager
	doc                          *document.Document
	elTitle, elPrompt, elHint    *document.Element
	elStaminaBack, elStaminaFill *document.Element
	elBubble, elBubbleTail       *document.Element
}

func NewGameHost(host *engine.Host) *GameHost {
	return &GameHost{host: host, player: world.NewPlayer(), npc: world.NewNPC(), camYaw: camStartYaw, camPitch: camStartPitch}
}

// MainLoaded is called once the entry stage has been loaded. Each map lives in
// its own stage; this binds the loaded stage to the game logic. The door in a
// stage loads the stage on the other side, see showMap.
func (g *GameHost) MainLoaded(host *engine.Host, res stages.LoadResult) {
	g.host = host
	host.SetSwapChainClearColor(matrix.NewColor(10.0/255, 10.0/255, 20.0/255, 1))

	if err := g.bindStage(res); err != nil {
		slog.Error("the entry stage does not match what the game expects", "error", err)
		host.Close()
		return
	}
	if err := g.setupUI(); err != nil {
		slog.Error("the game UI could not be loaded", "error", err)
		host.Close()
		return
	}
	g.setupAudio()
	g.setScreen(screenStart)

	updateId := host.Updater.AddUpdate(g.update)
	host.OnClose.Add(func() {
		host.Updater.RemoveUpdate(&updateId)
	})
}

func rgb(r, g, b uint8) matrix.Color {
	return matrix.NewColor(float32(r)/255, float32(g)/255, float32(b)/255, 1)
}

func u(px float64) matrix.Float { return matrix.Float(px * pxToUnit) }

// bindStage finds the entities authored in a stage (see the stage assets in
// the editor) that the game logic drives. Entities are looked up by name. The
// map the stage holds is detected from its map entity.
func (g *GameHost) bindStage(res stages.LoadResult) error {
	m := world.MapWood
	mapName := "Wood Map"
	if _, err := findEntity(res, mapName); err != nil {
		m, mapName = world.MapGrass, "Grass Map"
	}
	type target struct {
		dst  **engine.Entity
		name string
	}
	targets := []target{
		{&g.mapEntity, mapName},
		{&g.playerRoot, "Player"},
		{&g.model, "Player Model"},
		{&g.legs[0], "Leg L"},
		{&g.legs[1], "Leg R"},
		{&g.arms[0], "Arm L"},
		{&g.arms[1], "Arm R"},
		{&g.camEntity, "Camera"},
	}
	if m == world.MapWood {
		targets = append(targets,
			target{&g.npcRoot, "NPC"},
			target{&g.npcModel, "NPC Model"},
			target{&g.npcLegs[0], "NPC Leg L"},
			target{&g.npcLegs[1], "NPC Leg R"},
			target{&g.npcArms[0], "NPC Arm L"},
			target{&g.npcArms[1], "NPC Arm R"},
		)
	} else {
		g.npcRoot, g.npcModel = nil, nil
		g.npcLegs, g.npcArms = [2]*engine.Entity{}, [2]*engine.Entity{}
	}
	var err error
	for _, t := range targets {
		if *t.dst, err = findEntity(res, t.name); err != nil {
			return err
		}
	}
	if m == world.MapWood {
		for i, limb := range g.npcLegs {
			g.npcLegs[i] = g.addNPCPivot(limb, "NPC Leg Pivot")
		}
		for i, limb := range g.npcArms {
			g.npcArms[i] = g.addNPCPivot(limb, "NPC Arm Pivot")
		}
	}
	mirrorActiveState(res)
	// The stage camera module resets the camera from its transform every
	// frame, which fights updateCamera. Deactivated, it only provides the offset.
	g.camEntity.SetActive(false)
	g.stageRoots = res.Roots
	g.loadedMap = m
	if g.player.Map != m {
		// Only the entry stage can differ, e.g. when launching from the grass stage.
		g.player.Map, g.player.X, g.player.Y = m, 1, world.FloorSize/2
	}
	g.applyNPC()
	return nil
}

func findEntity(res stages.LoadResult, name string) (*engine.Entity, error) {
	for _, root := range res.Roots {
		if e := root.FindByName(name); e != nil {
			return e, nil
		}
	}
	return nil, fmt.Errorf("stage is missing the entity named %q", name)
}

// mirrorActiveState hides drawings along with their entity, as drawings are
// not hidden by their entity on their own.
func mirrorActiveState(res stages.LoadResult) {
	for _, e := range res.Entities {
		if sd := e.ShaderData(); sd != nil {
			e.OnActivate.Add(sd.Activate)
			e.OnDeactivate.Add(sd.Deactivate)
		}
	}
}

// loadStage unloads the current stage and loads the stage for the given map.
func (g *GameHost) loadStage(m world.MapID) error {
	key := stageKeys[m]
	data, err := g.host.AssetDatabase().Read(key)
	if err != nil {
		return fmt.Errorf("failed to read stage %q: %w", key, err)
	}
	s, err := stages.Deserialize(data)
	if err != nil {
		return fmt.Errorf("failed to deserialize stage %q: %w", key, err)
	}
	for _, root := range g.stageRoots {
		g.host.DestroyEntity(root)
	}
	g.stageRoots = nil
	return g.bindStage(s.Load(g.host))
}

func (g *GameHost) applyNPC() {
	if g.npcRoot == nil {
		return
	}
	g.npcRoot.Transform.SetLocalPosition(matrix.NewVec3(matrix.Float(g.npc.X), 0, matrix.Float(g.npc.Y)))
	g.npcModel.Transform.SetRotation(matrix.NewVec3(0, matrix.Float(g.npc.Yaw), 0))
	applyWalkAnimation(g.npcModel, g.npcLegs, g.npcArms, g.npc.Moving, g.npc.WalkPhase)
}

func (g *GameHost) addNPCPivot(limb *engine.Entity, name string) *engine.Entity {
	pivot := engine.NewEntity(g.host.WorkGroup())
	pivot.SetName(name)
	pivot.SetParent(g.npcModel)
	position := limb.Transform.WorldPosition()
	position.SetY(position.Y() + limb.Transform.Scale().Y()/2)
	pivot.Transform.SetWorldPosition(position)
	limb.SetParent(pivot)
	return pivot
}

func applyWalkAnimation(model *engine.Entity, legs, arms [2]*engine.Entity, moving bool, phase float64) {
	swing, bob := 0.0, 0.0
	if moving {
		swing = math.Sin(phase) * 35
		bob = math.Abs(math.Cos(phase)) * 2
	}
	model.Transform.SetLocalPosition(matrix.NewVec3(0, u(bob), 0))
	legs[0].Transform.SetRotation(matrix.NewVec3(matrix.Float(swing), 0, 0))
	legs[1].Transform.SetRotation(matrix.NewVec3(matrix.Float(-swing), 0, 0))
	arms[0].Transform.SetRotation(matrix.NewVec3(matrix.Float(-swing), 0, 0))
	arms[1].Transform.SetRotation(matrix.NewVec3(matrix.Float(swing), 0, 0))
}

func (g *GameHost) setupUI() error {
	g.ui = &ui.Manager{}
	g.ui.Init(g.host)
	doc, err := markup.DocumentFromHTMLAsset(g.ui, uiDocument, nil, nil)
	if err != nil {
		return err
	}
	g.doc = doc
	for id, dst := range map[string]**document.Element{
		"title":        &g.elTitle,
		"prompt":       &g.elPrompt,
		"hint":         &g.elHint,
		"stamina-back": &g.elStaminaBack,
		"stamina-fill": &g.elStaminaFill,
		"bubble":       &g.elBubble,
		"bubble-tail":  &g.elBubbleTail,
	} {
		elm, ok := doc.GetElementById(id)
		if !ok {
			return fmt.Errorf("%s is missing the element with id %q", uiDocument, id)
		}
		*dst = elm
	}
	return nil
}

// updateStamina sizes and colors the stamina bar for the current frame.
func (g *GameHost) updateStamina() {
	visible := g.screen == screenPlaying
	g.elStaminaBack.UI.SetVisibility(visible)
	g.elStaminaFill.UI.SetVisibility(visible)
	if !visible {
		return
	}
	frac := float32(g.player.Stamina / world.MaxStamina)
	g.elStaminaFill.UI.Layout().Scale(max(1, staminaBarWidth*frac), staminaBarHeight)
	if g.player.Stamina < world.StaminaMinToRun {
		g.elStaminaFill.UIPanel.SetColor(rgb(210, 70, 60))
	} else {
		g.elStaminaFill.UIPanel.SetColor(rgb(80, 200, 90))
	}
}

func (g *GameHost) setupAudio() {
	audio, adb := g.host.Audio(), g.host.AssetDatabase()
	for _, key := range []string{soundWood, soundGrass} {
		if _, err := audio.LoadSound(adb, key); err != nil {
			slog.Error("failed to load sound", "key", key, "error", err)
		}
	}
	audio.SetMusicVolume(0.6)
}

func (g *GameHost) setScreen(s screen) {
	g.screen = s
	switch s {
	case screenStart:
		g.setText("KaijuEngine", "Press any key to start", "")
	case screenPlaying:
		g.dialogueTimer = dialogueDuration
		g.setText("", "", "WASD: move    MOUSE: look    SHIFT: run    SPACE: end    ESC: exit")
		g.lockMouse()
	case screenEnd:
		g.host.Window.UnlockCursor()
		g.host.Window.ShowCursor()
		g.setText("Game Over", "Thanks for playing!", "")
	}
	g.setWorldVisible(s == screenPlaying)
}

// lockMouse hides the cursor and pins it to the window center so mouse
// movement can be read as a delta every frame.
func (g *GameHost) lockMouse() {
	w := g.host.Window
	w.HideCursor()
	w.LockCursor(w.Width()/2, w.Height()/2)
}

// updateMouseLook turns the camera by the mouse movement since last frame.
func (g *GameHost) updateMouseLook() {
	w := g.host.Window
	cx, cy := float32(w.Width()/2), float32(w.Height()/2)
	m := &w.Mouse
	dx, dy := float64(m.SX-cx), float64(m.SY-cy)
	// Recentering makes identical consecutive deltas register as movement.
	m.SetPosition(cx, cy, float32(w.Width()), float32(w.Height()))
	g.camYaw -= dx * camMouseSens
	g.camPitch = math.Max(camMinPitch, math.Min(camMaxPitch, g.camPitch+dy*camMouseSens))
}

func (g *GameHost) setText(title, prompt, hint string) {
	g.elTitle.InnerLabel().SetText(title)
	g.elPrompt.InnerLabel().SetText(prompt)
	g.elHint.InnerLabel().SetText(hint)
}

func (g *GameHost) setWorldVisible(visible bool) {
	g.playerRoot.SetActive(visible)
	g.mapEntity.SetActive(visible)
}

// showMap swaps to the stage on the other side of the door.
func (g *GameHost) showMap(m world.MapID) {
	if m == g.loadedMap {
		return
	}
	if err := g.loadStage(m); err != nil {
		slog.Error("failed to load the stage behind the door", "error", err)
		g.host.Close()
	}
}

// updateUI runs after the UI manager has finished updating for the frame.
func (g *GameHost) updateUI() {
	g.updateStamina()
	visible := g.screen == screenPlaying && g.dialogueTimer > 0
	var projected matrix.Vec3
	if visible {
		cam := g.host.PrimaryCamera()
		projected, visible = matrix.Mat4ToScreenSpace(
			matrix.NewVec3(matrix.Float(g.player.X), u(52), matrix.Float(g.player.Y)),
			cam.View(), cam.Projection(), cam.Viewport())
	}
	g.elBubble.UI.SetVisibility(visible)
	g.elBubbleTail.UI.SetVisibility(visible)
	if !visible {
		return
	}
	x := max(0, min(float32(g.host.Window.Width())-bubbleWidth, float32(projected.X())-bubbleWidth/2))
	y := float32(projected.Y()) - bubbleHeight - 12
	g.elBubble.UI.Layout().SetOffset(x, y)
	g.elBubbleTail.UI.Layout().SetOffset(float32(projected.X())-4, y+bubbleHeight)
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
		g.player.Jump()
	}
	g.dialogueTimer = math.Max(0, g.dialogueTimer-deltaTime)

	ix := g.axis(hid.KeyboardKeyA, hid.KeyboardKeyD)
	iy := g.axis(hid.KeyboardKeyW, hid.KeyboardKeyS)
	g.updateMouseLook()
	// Camera-relative movement: W goes where the camera looks.
	yaw := g.camYaw * math.Pi / 180
	fx, fz := math.Sin(yaw), math.Cos(yaw)
	wx, wz := fx*-iy+(-fz)*ix, fz*-iy+fx*ix
	if g.player.StepRunWorld(wx, wz, deltaTime, kb.HasShift() || kb.KeyDown(hid.KeyboardKeyLeftShift), &g.npc) {
		g.showMap(g.player.Map)
	}
	g.npc.Step(g.player, deltaTime)
	g.applyNPC()
	g.updateFootsteps(deltaTime)
	g.applyPlayer()
	g.updateCamera()
}

func (g *GameHost) updateFootsteps(dt float64) {
	if !g.player.Moving || !g.player.Grounded() {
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
	g.playerRoot.Transform.SetPosition(matrix.NewVec3(matrix.Float(p.X), matrix.Float(p.Height), matrix.Float(p.Y)))
	g.model.Transform.SetRotation(matrix.NewVec3(0, matrix.Float(p.Yaw), 0))
	applyWalkAnimation(g.model, g.legs, g.arms, p.Moving, p.WalkPhase)
}

// Third-person chase camera tuning, in world units (1 unit = 1 tile).
const (
	camRadius     = 3.9   // distance from the look-at point
	camLookAt     = 1.2   // height of the point the camera looks at
	camMouseSens  = 0.15  // degrees per pixel of mouse movement
	camMinPitch   = -15.0 // negative pitch puts the camera below head height, looking up
	camMaxPitch   = 60.0
	camStartYaw   = -135.0
	camStartPitch = 18.0
)

// updateCamera is a third-person chase camera that orbits the player. Yaw and
// pitch are driven by the mouse in updateMouseLook.
func (g *GameHost) updateCamera() {
	cam, ok := g.host.Cameras.Primary.Camera.(*cameras.StandardCamera)
	if !ok {
		return
	}
	yaw, pitch := g.camYaw*math.Pi/180, g.camPitch*math.Pi/180
	flat := math.Cos(pitch) * camRadius
	px, pz := g.player.X, g.player.Y
	cam.SetPositionAndLookAt(
		matrix.NewVec3(matrix.Float(px-math.Sin(yaw)*flat), matrix.Float(camLookAt+math.Sin(pitch)*camRadius), matrix.Float(pz-math.Cos(yaw)*flat)),
		matrix.NewVec3(matrix.Float(px), camLookAt, matrix.Float(pz)))
}
