package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Manager manages input events
type Manager struct {
	quit           bool
	horizontalAxis float64
	verticalAxis   float64
	anyInput       bool
	endRequested   bool
}

// NewManager creates a new input manager
func NewManager() *Manager {
	return &Manager{}
}

// Update refreshes the current keyboard state.
func (m *Manager) Update() {
	m.update(
		ebiten.IsKeyPressed(ebiten.KeyEscape),
		ebiten.IsKeyPressed(ebiten.KeyA),
		ebiten.IsKeyPressed(ebiten.KeyD),
	)
	m.updateVertical(ebiten.IsKeyPressed(ebiten.KeyW), ebiten.IsKeyPressed(ebiten.KeyS))
	m.updateAnyInput(anyInputPressed())
	m.updateEndRequested(inpututil.IsKeyJustPressed(ebiten.KeySpace))
}

// anyInputPressed reports whether any keyboard key or mouse button is currently pressed.
func anyInputPressed() bool {
	if len(inpututil.AppendPressedKeys(nil)) > 0 {
		return true
	}
	return ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
}

func (m *Manager) update(escape, left, right bool) {
	if escape {
		m.quit = true
	}

	m.horizontalAxis = 0
	if left {
		m.horizontalAxis--
	}
	if right {
		m.horizontalAxis++
	}
}

// updateAnyInput records whether any input was received this frame.
func (m *Manager) updateAnyInput(pressed bool) {
	m.anyInput = pressed
}

// updateEndRequested records whether the end-game key was pressed this frame.
func (m *Manager) updateEndRequested(pressed bool) {
	m.endRequested = pressed
}

// GetQuit checks if quit signal was received
func (m *Manager) GetQuit() bool {
	return m.quit
}

// GetAnyInput reports whether any keyboard key or mouse button was pressed on the last update.
func (m *Manager) GetAnyInput() bool {
	return m.anyInput
}

// GetEndRequested reports whether the Space key was just pressed on the last update.
func (m *Manager) GetEndRequested() bool {
	return m.endRequested
}

// GetHorizontalAxis returns -1 for left, 1 for right, and 0 when idle.
func (m *Manager) GetHorizontalAxis() float64 {
	return m.horizontalAxis
}

// SetQuit sets the quit flag
func (m *Manager) SetQuit(quit bool) {
	m.quit = quit
}

// updateVertical records the vertical axis: -1 for up (W), 1 for down (S).
func (m *Manager) updateVertical(up, down bool) {
	m.verticalAxis = 0
	if up {
		m.verticalAxis--
	}
	if down {
		m.verticalAxis++
	}
}

// GetVerticalAxis returns -1 for up, 1 for down, and 0 when idle.
func (m *Manager) GetVerticalAxis() float64 {
	return m.verticalAxis
}
