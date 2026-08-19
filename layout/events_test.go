package layout

import "testing"

func TestEventQueueHoverBubblesAndLeaves(t *testing.T) {
	leaf := &Box{Name: "leaf", Position: Vec2i{X: 10, Y: 10}, Size: Vec2i{X: 20, Y: 20}}
	mid := &Box{Name: "mid", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}, Children: []*Box{leaf}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{mid}}

	var entered, left []string
	q := NewEventQueue(root)
	for _, b := range []*Box{root, mid, leaf} {
		b := b
		q.Register(b, EventHoverEnter, func(target *Box, event PointerEvent) error {
			entered = append(entered, target.Name)
			return nil
		})
		q.Register(b, EventHoverLeave, func(target *Box, event PointerEvent) error {
			left = append(left, target.Name)
			return nil
		})
	}

	// move onto leaf - every ancestor on the path should enter.
	q.HandlePointerMotion(Vec2i{X: 15, Y: 15})
	q.Dispatch()
	if got, want := entered, []string{"root", "mid", "leaf"}; !namesEqual(got, want) {
		t.Fatalf("enter: got %v, want %v", got, want)
	}
	if len(left) != 0 {
		t.Fatalf("expected no leaves yet, got %v", left)
	}

	// move entirely outside root - everything should leave, root first.
	entered = nil
	q.HandlePointerMotion(Vec2i{X: 500, Y: 500})
	q.Dispatch()
	if len(entered) != 0 {
		t.Fatalf("expected no new enters, got %v", entered)
	}
	if got, want := left, []string{"root", "mid", "leaf"}; !namesEqual(got, want) {
		t.Fatalf("leave: got %v, want %v", got, want)
	}
}

func TestEventQueueHoverBetweenSiblingsOnlyDiffs(t *testing.T) {
	a := &Box{Name: "a", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 20, Y: 20}}
	b := &Box{Name: "b", Position: Vec2i{X: 30, Y: 0}, Size: Vec2i{X: 20, Y: 20}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{a, b}}

	var entered, left []string
	q := NewEventQueue(root)
	for _, box := range []*Box{root, a, b} {
		box := box
		q.Register(box, EventHoverEnter, func(target *Box, event PointerEvent) error {
			entered = append(entered, target.Name)
			return nil
		})
		q.Register(box, EventHoverLeave, func(target *Box, event PointerEvent) error {
			left = append(left, target.Name)
			return nil
		})
	}

	q.HandlePointerMotion(Vec2i{X: 10, Y: 10}) // over a
	q.Dispatch()
	entered, left = nil, nil

	q.HandlePointerMotion(Vec2i{X: 35, Y: 10}) // over b - root stays hovered throughout
	q.Dispatch()
	if got, want := entered, []string{"b"}; !namesEqual(got, want) {
		t.Fatalf("enter: got %v, want %v", got, want)
	}
	if got, want := left, []string{"a"}; !namesEqual(got, want) {
		t.Fatalf("leave: got %v, want %v", got, want)
	}
}

func TestEventQueuePressAndClick(t *testing.T) {
	target := &Box{Name: "target", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}}
	other := &Box{Name: "other", Position: Vec2i{X: 60, Y: 0}, Size: Vec2i{X: 50, Y: 50}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 200, Y: 200}, Children: []*Box{target, other}}

	var kinds []EventKind
	q := NewEventQueue(root)
	for _, kind := range []EventKind{EventPressDown, EventPressUp, EventClick} {
		kind := kind
		q.Register(target, kind, func(t *Box, event PointerEvent) error {
			kinds = append(kinds, kind)
			return nil
		})
	}

	// press and release over the same box: PressDown, PressUp, Click.
	q.HandlePointerDown(Vec2i{X: 10, Y: 10})
	q.HandlePointerUp(Vec2i{X: 10, Y: 10})
	q.Dispatch()
	if got, want := kinds, []EventKind{EventPressDown, EventPressUp, EventClick}; !kindsEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	// press over target, release over other: PressDown and PressUp still
	// fire for target (the box that was actually pressed), but no Click.
	kinds = nil
	q.HandlePointerDown(Vec2i{X: 10, Y: 10})
	q.HandlePointerUp(Vec2i{X: 70, Y: 10})
	q.Dispatch()
	if got, want := kinds, []EventKind{EventPressDown, EventPressUp}; !kindsEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestEventQueueMultipleHandlersRun(t *testing.T) {
	box := &Box{Name: "box", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{box}}

	var calls int
	q := NewEventQueue(root)
	q.Register(box, EventHoverEnter, func(target *Box, event PointerEvent) error {
		calls++
		return nil
	})
	q.Register(box, EventHoverEnter, func(target *Box, event PointerEvent) error {
		calls++
		return nil
	})

	q.HandlePointerMotion(Vec2i{X: 10, Y: 10})
	q.Dispatch()
	if calls != 2 {
		t.Fatalf("expected 2 handler calls, got %d", calls)
	}
}

func TestEventQueuePushEventProcessedSameDispatch(t *testing.T) {
	box := &Box{Name: "box", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{box}}

	var customFired bool
	q := NewEventQueue(root)
	q.Register(box, EventHoverEnter, func(target *Box, event PointerEvent) error {
		event.Queue.PushEvent(EventCustom, target)
		return nil
	})
	q.Register(box, EventCustom, func(target *Box, event PointerEvent) error {
		customFired = true
		return nil
	})

	q.HandlePointerMotion(Vec2i{X: 10, Y: 10})
	q.Dispatch()
	if !customFired {
		t.Fatal("expected pushed EventCustom to fire within the same Dispatch call")
	}
}

// TestEventQueuePressAndClickBubbles covers a composite component (like
// components.IconButton): a wrapper box registers press/click on itself,
// but the pointer actually lands on one of its children (an icon or label
// leaf, here just "leaf"). Press/click must bubble through the whole
// HitTest path like hover already does, not fire only for the deepest box,
// or the wrapper never sees the click at all.
func TestEventQueuePressAndClickBubbles(t *testing.T) {
	leaf := &Box{Name: "leaf", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 20, Y: 20}}
	wrapper := &Box{Name: "wrapper", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}, Children: []*Box{leaf}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 200, Y: 200}, Children: []*Box{wrapper}}

	var kinds []EventKind
	q := NewEventQueue(root)
	for _, kind := range []EventKind{EventPressDown, EventPressUp, EventClick} {
		kind := kind
		q.Register(wrapper, kind, func(target *Box, event PointerEvent) error {
			kinds = append(kinds, kind)
			return nil
		})
	}

	// pressing and releasing on leaf (a child of wrapper, and the deepest
	// box HitTest finds) must still fire wrapper's handlers.
	q.HandlePointerDown(Vec2i{X: 10, Y: 10})
	q.HandlePointerUp(Vec2i{X: 10, Y: 10})
	q.Dispatch()
	if got, want := kinds, []EventKind{EventPressDown, EventPressUp, EventClick}; !kindsEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func kindsEqual(got, want []EventKind) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
