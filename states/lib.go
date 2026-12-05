package states

import (
	"errors"
	"fmt"
	"log"
	"os"

	a "github.com/x-hgg-x/goecsengine/systems/animation"
	i "github.com/x-hgg-x/goecsengine/systems/input"
	s "github.com/x-hgg-x/goecsengine/systems/sprite"
	u "github.com/x-hgg-x/goecsengine/systems/ui"
	"github.com/x-hgg-x/goecsengine/utils"
	w "github.com/x-hgg-x/goecsengine/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// TransType is a transition type
type TransType int

const (
	// TransNone does nothing
	TransNone TransType = iota
	// TransPop removes the active state and resume the next state
	TransPop
	// TransPush pauses the active state and add new states to the stack
	TransPush
	// TransSwitch removes the active state and replace it by a new one
	TransSwitch
	// TransReplace removes all states and insert a new stack
	TransReplace
	// TransQuit removes all states and quit
	TransQuit
)

// Transition is a state transition
type Transition struct {
	Type      TransType
	NewStates []State
}

// State is a game state
type State interface {
	// Executed when the state begins
	OnStart(world w.World)
	// Executed when the state exits
	OnStop(world w.World)
	// Executed when a new state is pushed over this one
	OnPause(world w.World)
	// Executed when the state become active again (states pushed over this one have been popped)
	OnResume(world w.World)
	// Executed on every frame when the state is active
	Update(world w.World) Transition
}

// StateMachine contains a stack of states.
// Only the top state is active.
type StateMachine struct {
	states         []State
	lastTransition Transition
	transitionErr  error
}

// Init creates a new state machine with an initial state
func Init(s State, world w.World) StateMachine {
	if s == nil {
		utils.LogFatalf("initial state must not be nil")
	}
	s.OnStart(world)
	return StateMachine{
		states:         []State{s},
		lastTransition: Transition{Type: TransNone, NewStates: []State{}},
	}
}

// Active reports whether the state machine currently has an active state and no
// unrecoverable transition error.
func (sm *StateMachine) Active() bool {
	return sm.transitionErr == nil && len(sm.states) > 0
}

// TransitionError returns the last transition validation error, if any.
func (sm *StateMachine) TransitionError() error {
	return sm.transitionErr
}

// Update updates the state machine.
//
// The transition returned by the active state is applied before this frame
// finishes. The newly active state is updated on the next frame after input
// has been sampled again, so the input that requested a transition cannot be
// interpreted by the layer restored in the same transition.
func (sm *StateMachine) Update(world w.World) {
	if sm.transitionErr != nil || len(sm.states) == 0 {
		return
	}

	// Run pre-game systems
	i.InputSystem(world)
	u.UISystem(world)

	// Run state update function with game systems
	sm.lastTransition = sm.states[len(sm.states)-1].Update(world)

	if sm.lastTransition.Type != TransNone {
		if err := sm.applyTransition(world, sm.lastTransition); err != nil {
			sm.transitionErr = err
			log.Printf("state machine transition failed: %v", err)
			return
		}
	}

	// An empty stack has no active layer. Stop the frame here instead of
	// indexing a missing state or continuing world systems.
	if len(sm.states) == 0 {
		return
	}

	// Run post-game systems
	a.AnimationSystem(world)
	s.TransformSystem(world)
}

// applyTransition validates and applies exactly one transition.
func (sm *StateMachine) applyTransition(world w.World, transition Transition) error {
	switch transition.Type {
	case TransNone:
		return nil
	case TransPop:
		if len(sm.states) == 0 {
			return errors.New("pop transition requires at least one state")
		}
		sm._Pop(world)
		return nil
	case TransPush:
		if len(sm.states) == 0 {
			return errors.New("push transition requires an active state")
		}
		if len(transition.NewStates) == 0 {
			return errors.New("push transition requires at least one new state")
		}
		if err := validateStates(transition.NewStates); err != nil {
			return err
		}
		sm._Push(world, transition.NewStates)
		return nil
	case TransSwitch:
		if len(sm.states) == 0 {
			return errors.New("switch transition requires an active state")
		}
		if len(transition.NewStates) != 1 {
			return fmt.Errorf("switch transition accepts only one new state, got %d", len(transition.NewStates))
		}
		if transition.NewStates[0] == nil {
			return errors.New("switch transition new state must not be nil")
		}
		sm._Switch(world, transition.NewStates)
		return nil
	case TransReplace:
		if err := validateStates(transition.NewStates); err != nil {
			return err
		}
		sm._Replace(world, transition.NewStates)
		return nil
	case TransQuit:
		sm._Quit(world)
		return nil
	default:
		return fmt.Errorf("unknown transition type %d", transition.Type)
	}
}

func validateStates(states []State) error {
	for i, state := range states {
		if state == nil {
			return fmt.Errorf("new state at index %d must not be nil", i)
		}
	}
	return nil
}

// Draw draws the screen after a state update
func (sm *StateMachine) Draw(world w.World, screen *ebiten.Image) {
	// Run drawing systems
	s.RenderSpriteSystem(world, screen)
	u.RenderUISystem(world, screen)
}

// Remove the active state and resume the next state
func (sm *StateMachine) _Pop(world w.World) {
	sm.states[len(sm.states)-1].OnStop(world)
	sm.states = sm.states[:len(sm.states)-1]

	if len(sm.states) > 0 {
		sm.states[len(sm.states)-1].OnResume(world)
	}
}

// Pause the active state and add new states to the stack
func (sm *StateMachine) _Push(world w.World, newStates []State) {
	if len(newStates) > 0 {
		sm.states[len(sm.states)-1].OnPause(world)

		for _, state := range newStates[:len(newStates)-1] {
			state.OnStart(world)
			state.OnPause(world)
		}
		newStates[len(newStates)-1].OnStart(world)

		sm.states = append(sm.states, newStates...)
	}
}

// Remove the active state and replace it by a new one
func (sm *StateMachine) _Switch(world w.World, newStates []State) {
	if len(newStates) != 1 {
		utils.LogFatalf("switch transition accept only one new state")
	}

	sm.states[len(sm.states)-1].OnStop(world)
	newStates[0].OnStart(world)
	sm.states[len(sm.states)-1] = newStates[0]
}

// Remove all states and insert a new stack
func (sm *StateMachine) _Replace(world w.World, newStates []State) {
	for len(sm.states) > 0 {
		sm.states[len(sm.states)-1].OnStop(world)
		sm.states = sm.states[:len(sm.states)-1]
	}

	if len(newStates) > 0 {
		for _, state := range newStates[:len(newStates)-1] {
			state.OnStart(world)
			state.OnPause(world)
		}
		newStates[len(newStates)-1].OnStart(world)
	}
	sm.states = newStates
}

// Remove all states and quit
func (sm *StateMachine) _Quit(world w.World) {
	for len(sm.states) > 0 {
		sm.states[len(sm.states)-1].OnStop(world)
		sm.states = sm.states[:len(sm.states)-1]
	}
	os.Exit(0)
}
