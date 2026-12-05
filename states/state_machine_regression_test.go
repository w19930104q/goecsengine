package states

import (
	"testing"

	w "github.com/x-hgg-x/goecsengine/world"
)

type regressionMockState struct {
	name       string
	events     *[]string
	updates    int
	starts     int
	stops      int
	pauses     int
	resumes    int
	transition Transition
	updateFn   func(*regressionMockState) Transition
}

func (s *regressionMockState) record(event string) {
	if s.events != nil {
		*s.events = append(*s.events, s.name+":"+event)
	}
}

func (s *regressionMockState) OnStart(w.World) {
	s.starts++
	s.record("start")
}

func (s *regressionMockState) OnStop(w.World) {
	s.stops++
	s.record("stop")
}

func (s *regressionMockState) OnPause(w.World) {
	s.pauses++
	s.record("pause")
}

func (s *regressionMockState) OnResume(w.World) {
	s.resumes++
	s.record("resume")
}

func (s *regressionMockState) Update(world w.World) Transition {
	s.updates++
	s.record("update")
	if s.updateFn != nil {
		return s.updateFn(s)
	}
	return s.transition
}

func newRegressionWorld() w.World {
	return w.InitWorld(nil)
}

func assertEvents(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("event count = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("event[%d] = %q, want %q; full events: %v", i, got[i], want[i], got)
		}
	}
}

func TestNestedReturnAppliesCorrectLayerImmediately(t *testing.T) {
	events := make([]string, 0, 24)
	world := newRegressionWorld()

	battle := &regressionMockState{name: "battle", events: &events}
	pause := &regressionMockState{name: "pause", events: &events}
	settings := &regressionMockState{name: "settings", events: &events}

	battle.updateFn = func(s *regressionMockState) Transition {
		if s.updates == 1 {
			return Transition{Type: TransPush, NewStates: []State{pause}}
		}
		return Transition{}
	}
	pause.updateFn = func(s *regressionMockState) Transition {
		switch s.updates {
		case 1:
			return Transition{Type: TransPush, NewStates: []State{settings}}
		case 2:
			return Transition{Type: TransPop}
		default:
			return Transition{}
		}
	}
	settings.updateFn = func(s *regressionMockState) Transition {
		if s.updates == 1 {
			return Transition{Type: TransPop}
		}
		return Transition{}
	}

	sm := Init(battle, world)

	// Frame 1: battle opens the pause menu. The start callback must run in
	// the same Update call that produced the push transition.
	sm.Update(world)
	assertEvents(t, events,
		"battle:start",
		"battle:update",
		"battle:pause",
		"pause:start",
	)
	if len(sm.states) != 2 || sm.states[1] != pause {
		t.Fatalf("stack after battle push = %#v, want [battle pause]", sm.states)
	}
	if pause.updates != 0 {
		t.Fatalf("pause updates = %d before its first frame, want 0", pause.updates)
	}

	// Frame 2: pause opens settings.
	sm.Update(world)
	assertEvents(t, events,
		"battle:start",
		"battle:update",
		"battle:pause",
		"pause:start",
		"pause:update",
		"pause:pause",
		"settings:start",
	)
	if len(sm.states) != 3 || sm.states[2] != settings {
		t.Fatalf("stack after pause push = %#v, want [battle pause settings]", sm.states)
	}

	// Frame 3: settings returns. Only settings is stopped and pause is resumed.
	sm.Update(world)
	assertEvents(t, events,
		"battle:start",
		"battle:update",
		"battle:pause",
		"pause:start",
		"pause:update",
		"pause:pause",
		"settings:start",
		"settings:update",
		"settings:stop",
		"pause:resume",
	)
	if len(sm.states) != 2 || sm.states[len(sm.states)-1] != pause {
		t.Fatalf("stack after settings pop = %#v, want [battle pause]", sm.states)
	}
	if battle.resumes != 0 {
		t.Fatalf("battle resumed after settings return; want only pause resumed")
	}
	if pause.updates != 1 {
		t.Fatalf("pause updates after settings return = %d, want 1; restored layer must wait for next frame", pause.updates)
	}

	// Frame 4: pause returns to battle. This is one additional pop and no
	// layer is skipped.
	sm.Update(world)
	assertEvents(t, events,
		"battle:start",
		"battle:update",
		"battle:pause",
		"pause:start",
		"pause:update",
		"pause:pause",
		"settings:start",
		"settings:update",
		"settings:stop",
		"pause:resume",
		"pause:update",
		"pause:stop",
		"battle:resume",
	)
	if len(sm.states) != 1 || sm.states[0] != battle {
		t.Fatalf("stack after pause pop = %#v, want [battle]", sm.states)
	}
	if battle.updates != 1 {
		t.Fatalf("battle updates immediately after resume = %d, want 1 from opening frame", battle.updates)
	}

	// Frame 5: the restored battle receives its next fresh update.
	sm.Update(world)
	if battle.updates != 2 {
		t.Fatalf("battle updates on next frame = %d, want 2", battle.updates)
	}
}

func TestTransitionTypesRemainCompatible(t *testing.T) {
	t.Run("push multiple states", func(t *testing.T) {
		events := make([]string, 0, 12)
		world := newRegressionWorld()
		root := &regressionMockState{name: "root", events: &events}
		first := &regressionMockState{name: "first", events: &events}
		top := &regressionMockState{name: "top", events: &events}
		root.transition = Transition{Type: TransPush, NewStates: []State{first, top}}

		sm := Init(root, world)
		sm.Update(world)

		assertEvents(t, events,
			"root:start",
			"root:update",
			"root:pause",
			"first:start",
			"first:pause",
			"top:start",
		)
		if len(sm.states) != 3 || sm.states[2] != top {
			t.Fatalf("stack = %#v, want root/first/top", sm.states)
		}
	})

	t.Run("switch", func(t *testing.T) {
		events := make([]string, 0, 8)
		world := newRegressionWorld()
		root := &regressionMockState{name: "root", events: &events}
		next := &regressionMockState{name: "next", events: &events}
		root.transition = Transition{Type: TransSwitch, NewStates: []State{next}}

		sm := Init(root, world)
		sm.Update(world)

		assertEvents(t, events,
			"root:start",
			"root:update",
			"root:stop",
			"next:start",
		)
		if len(sm.states) != 1 || sm.states[0] != next {
			t.Fatalf("stack = %#v, want [next]", sm.states)
		}
	})

	t.Run("replace", func(t *testing.T) {
		events := make([]string, 0, 12)
		world := newRegressionWorld()
		root := &regressionMockState{name: "root", events: &events}
		first := &regressionMockState{name: "first", events: &events}
		top := &regressionMockState{name: "top", events: &events}
		root.transition = Transition{Type: TransReplace, NewStates: []State{first, top}}

		sm := Init(root, world)
		sm.Update(world)

		assertEvents(t, events,
			"root:start",
			"root:update",
			"root:stop",
			"first:start",
			"first:pause",
			"top:start",
		)
		if len(sm.states) != 2 || sm.states[0] != first || sm.states[1] != top {
			t.Fatalf("stack = %#v, want [first top]", sm.states)
		}
	})
}

func TestEmptyStackStopsFurtherWorldUpdates(t *testing.T) {
	events := make([]string, 0, 6)
	world := newRegressionWorld()
	root := &regressionMockState{
		name:       "root",
		events:     &events,
		transition: Transition{Type: TransPop},
	}

	sm := Init(root, world)
	sm.Update(world)

	if sm.Active() {
		t.Fatal("state machine remains active after popping its only state")
	}
	if sm.TransitionError() != nil {
		t.Fatalf("unexpected transition error: %v", sm.TransitionError())
	}
	if root.stops != 1 || len(sm.states) != 0 {
		t.Fatalf("root stops = %d, stack length = %d; want one stop and empty stack", root.stops, len(sm.states))
	}
	if root.updates != 1 {
		t.Fatalf("root updates = %d, want the frame that requested pop", root.updates)
	}

	sm.Update(world)
	sm.Update(world)
	if root.updates != 1 {
		t.Fatalf("root updates after empty stack = %d, want 1", root.updates)
	}
}

func TestInvalidTransitionsStopMachine(t *testing.T) {
	testCases := map[string]Transition{
		"unknown type":     {Type: TransType(99)},
		"push no states":   {Type: TransPush},
		"switch no states": {Type: TransSwitch},
		"switch many states": {
			Type:      TransSwitch,
			NewStates: []State{&regressionMockState{name: "a"}, &regressionMockState{name: "b"}},
		},
		"replace nil state": {
			Type:      TransReplace,
			NewStates: []State{nil},
		},
	}

	for name, transition := range testCases {
		t.Run(name, func(t *testing.T) {
			world := newRegressionWorld()
			root := &regressionMockState{name: "root", transition: transition}
			sm := Init(root, world)

			sm.Update(world)
			if sm.TransitionError() == nil {
				t.Fatal("expected transition validation error")
			}
			if sm.Active() {
				t.Fatal("state machine reports active after failed transition")
			}
			if root.updates != 1 {
				t.Fatalf("root updates after failed frame = %d, want 1", root.updates)
			}

			sm.Update(world)
			sm.Update(world)
			if root.updates != 1 {
				t.Fatalf("root updates after failed transition = %d, want 1", root.updates)
			}
		})
	}
}
