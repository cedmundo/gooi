package layout

import "testing"

// pathNames maps a HitTest/FindScrollableAt path to its Box.Name sequence,
// so test expectations can be written as plain strings instead of pointer
// comparisons.
func pathNames(path []*Box) []string {
	names := make([]string, len(path))
	for i, b := range path {
		names[i] = b.Name
	}
	return names
}

func namesEqual(got, want []string) bool {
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

func TestHitTestOutsideRoot(t *testing.T) {
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}}
	if path := root.HitTest(Vec2i{X: 200, Y: 200}); path != nil {
		t.Fatalf("expected nil path outside root, got %v", pathNames(path))
	}
}

func TestHitTestNestedChain(t *testing.T) {
	leaf := &Box{Name: "leaf", Position: Vec2i{X: 10, Y: 10}, Size: Vec2i{X: 20, Y: 20}}
	mid := &Box{Name: "mid", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 50, Y: 50}, Children: []*Box{leaf}}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{mid}}

	path := root.HitTest(Vec2i{X: 15, Y: 15})
	want := []string{"root", "mid", "leaf"}
	if !namesEqual(pathNames(path), want) {
		t.Fatalf("got %v, want %v", pathNames(path), want)
	}

	// a point inside root and mid but outside leaf should stop at mid.
	path = root.HitTest(Vec2i{X: 40, Y: 40})
	want = []string{"root", "mid"}
	if !namesEqual(pathNames(path), want) {
		t.Fatalf("got %v, want %v", pathNames(path), want)
	}
}

func TestHitTestZIndexPicksTopmost(t *testing.T) {
	// declared in "back" (low ZIndex) first, "front" (high ZIndex) second -
	// paint order must still put front on top regardless of declaration order.
	back := &Box{Name: "back", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 60, Y: 60}, ZIndex: 0}
	front := &Box{Name: "front", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 60, Y: 60}, ZIndex: 2}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{front, back}}

	path := root.HitTest(Vec2i{X: 30, Y: 30})
	want := []string{"root", "front"}
	if !namesEqual(pathNames(path), want) {
		t.Fatalf("got %v, want %v", pathNames(path), want)
	}
}

func TestHitTestAbsoluteOverlay(t *testing.T) {
	// PositionAbsolute children aren't laid out via flow, but they're still
	// ordinary Children and must be hit-testable like any other box.
	overlay := &Box{Name: "overlay", Position: Vec2i{X: 5, Y: 5}, Size: Vec2i{X: 10, Y: 10}, PositionMode: PositionAbsolute}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{overlay}}

	path := root.HitTest(Vec2i{X: 8, Y: 8})
	want := []string{"root", "overlay"}
	if !namesEqual(pathNames(path), want) {
		t.Fatalf("got %v, want %v", pathNames(path), want)
	}
}

func TestFindScrollableAtPicksTopmostOverlapping(t *testing.T) {
	behind := &Box{Name: "behind", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 60, Y: 60}, Overflow: OverflowScroll, ZIndex: 0}
	ahead := &Box{Name: "ahead", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 60, Y: 60}, Overflow: OverflowScroll, ZIndex: 1}
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}, Children: []*Box{behind, ahead}}

	found := root.FindScrollableAt(Vec2i{X: 30, Y: 30})
	if found == nil || found.Name != "ahead" {
		got := "nil"
		if found != nil {
			got = found.Name
		}
		t.Fatalf("got %s, want ahead", got)
	}
}

func TestFindScrollableAtMiss(t *testing.T) {
	root := &Box{Name: "root", Position: Vec2i{X: 0, Y: 0}, Size: Vec2i{X: 100, Y: 100}}
	if found := root.FindScrollableAt(Vec2i{X: 30, Y: 30}); found != nil {
		t.Fatalf("expected nil, got %s", found.Name)
	}
}
