package main

import (
	"game/world"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
)

// DoorAssembly holds references to the grouped door components.
// This demonstrates using code graph to combine the door frame,
// door, and doorknob as a single logical object.
type DoorAssembly struct {
	root    *engine.Entity // The parent container
	frame   *engine.Entity
	door    *engine.Entity
	knob    *engine.Entity
}

// createDoorAssembly creates a new door assembly by grouping three separate
// door-related entities under a common parent. This follows the same pattern
// as addNPCPivot in game_host.go, using SetParent to establish hierarchy.
func createDoorAssembly(host *engine.Host, doorFrame, door, doorKnob *engine.Entity) *DoorAssembly {
	// Create the parent container entity
	assembly := engine.NewEntity(host.WorkGroup())
	assembly.SetName("Door Assembly")

	// Position the assembly at the door frame's location
	assembly.Transform.SetWorldPosition(doorFrame.Transform.WorldPosition())
	assembly.Transform.SetRotation(doorFrame.Transform.Rotation())

	// Parent the three components to the assembly
	doorFrame.SetParent(assembly)
	door.SetParent(assembly)
	doorKnob.SetParent(assembly)

	return &DoorAssembly{
		root:  assembly,
		frame: doorFrame,
		door:  door,
		knob:  doorKnob,
	}
}

// findDoorComponents searches the stage's entity list for door-related components.
// Uses the same approach as findEntity in game_host.go.
func findDoorComponents(res stages.LoadResult) (frame, door, knob *engine.Entity) {
	for _, e := range res.Entities {
		name := e.Name()
		switch name {
		case "Door Frame":
			frame = e
		case "Door":
			door = e
		case "Door Knob":
			knob = e
		}
	}
	return
}

// groupDoorForMap prepares the door assembly for a specific map.
// This can be called during stage loading if the editor's stage file
// doesn't already have the grouping.
func groupDoorForMap(host *engine.Host, res stages.LoadResult, mapID world.MapID) *DoorAssembly {
	frame, door, knob := findDoorComponents(res)
	if frame == nil || door == nil || knob == nil {
		// If components don't exist, return nil
		// (They should exist in the current stage files)
		return nil
	}

	// Create the door assembly
	assembly := createDoorAssembly(host, frame, door, knob)

	return assembly
}

// Transform methods on DoorAssembly allow operating on the door as a single unit
// These demonstrate how the grouping enables unified control

// SetWorldPosition moves the entire door assembly to a new world position.
func (da *DoorAssembly) SetWorldPosition(pos matrix.Vec3) {
	if da != nil && da.root != nil {
		da.root.Transform.SetWorldPosition(pos)
	}
}

// GetWorldPosition returns the assembly's current world position.
func (da *DoorAssembly) GetWorldPosition() matrix.Vec3 {
	if da != nil && da.root != nil {
		return da.root.Transform.WorldPosition()
	}
	return matrix.NewVec3(0, 0, 0)
}

// SetActive toggles the visibility and activity of the entire door assembly.
func (da *DoorAssembly) SetActive(active bool) {
	if da != nil && da.root != nil {
		da.root.SetActive(active)
		// Note: Parent's active state automatically affects children
	}
}

// IsActive reports whether the door assembly is active.
func (da *DoorAssembly) IsActive() bool {
	if da != nil && da.root != nil {
		return da.root.IsActive()
	}
	return false
}

// Root returns the parent entity that groups all door components.
func (da *DoorAssembly) Root() *engine.Entity {
	if da != nil {
		return da.root
	}
	return nil
}

// Frame returns the door frame entity.
func (da *DoorAssembly) Frame() *engine.Entity {
	if da != nil {
		return da.frame
	}
	return nil
}

// Door returns the door entity.
func (da *DoorAssembly) Door() *engine.Entity {
	if da != nil {
		return da.door
	}
	return nil
}

// Knob returns the door knob entity.
func (da *DoorAssembly) Knob() *engine.Entity {
	if da != nil {
		return da.knob
	}
	return nil
}

// CodeGraphExplanation demonstrates how this uses code graph to combine objects:
//
// ENTITY HIERARCHY (using SetParent - from engine/Entity API):
// - Door Assembly (parent container)
//   ├── Door Frame (child)
//   ├── Door (child)
//   └── Door Knob (child)
//
// RELATIONSHIPS:
// 1. SetParent() establishes the hierarchy
//    - doorFrame.SetParent(assembly)
//    - door.SetParent(assembly)
//    - doorKnob.SetParent(assembly)
//
// 2. Transform inheritance
//    - Children inherit parent's transform
//    - Local positions remain relative to parent
//    - SetActive() on parent affects all children
//
// 3. Scene Graph Benefits
//    - Single entity operations affect all children
//    - Unified selection in editor
//    - Cleaner hierarchy organization
//    - Easier to manage related components
//
// SIMILAR PATTERN IN CODEBASE:
// See game_host.go:224-233 (addNPCPivot) for the runtime parenting pattern:
//   pivot := engine.NewEntity(...)
//   pivot.SetName(name)
//   pivot.SetParent(g.npcModel)       // Establish parent
//   limb.SetParent(pivot)              // Reparent child
//
// This door_grouping.go file demonstrates the same technique applied to
// grouping the door components, making them behave as a single unit
// through the entity hierarchy (scene graph).
