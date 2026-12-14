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

// AlignCenter has to center within the content area (between the near and
// far padding), like AlignStart/AlignEnd already respect padding - with
// unequal padding on the two sides, centering on the whole box puts the
// child off-center, or even on top of the padding.
func TestCenterAlignRespectsAsymmetricPadding(t *testing.T) {
	child := &Box{Name: "child", Size: Vec2i{X: 40, Y: 20}}
	parent := &Box{
		Name:       "parent",
		Flow:       FlowHorizontal,
		Size:       Vec2i{X: 200, Y: 100},
		Padding:    Rect4i{Left: 100, Top: 40},
		LineAlign:  AlignCenter,
		CrossAlign: AlignCenter,
		Children:   []*Box{child},
	}
	parent.measurePositionsPass()

	// content area is x 100..200, y 40..100
	if want := (Vec2i{X: 130, Y: 60}); child.Position != want {
		t.Fatalf("flow child at %v, want %v", child.Position.String(), want.String())
	}

	abs := &Box{Name: "abs", Size: Vec2i{X: 40, Y: 20}, PositionMode: PositionAbsolute, AnchorX: AlignCenter, AnchorY: AlignCenter}
	parent.Children = []*Box{abs}
	parent.measurePositionsPass()
	if want := (Vec2i{X: 130, Y: 60}); abs.Position != want {
		t.Fatalf("absolute child at %v, want %v", abs.Position.String(), want.String())
	}

	wrapped := &Box{Name: "wrapped", Size: Vec2i{X: 40, Y: 20}}
	parent.Overflow = OverflowWrap
	parent.Children = []*Box{wrapped}
	parent.measurePositionsPass()
	if want := (Vec2i{X: 130, Y: 60}); wrapped.Position != want {
		t.Fatalf("wrapped child at %v, want %v", wrapped.Position.String(), want.String())
	}
}

// With equal padding on both sides AlignCenter must keep placing children
// exactly where it always has.
func TestCenterAlignSymmetricPaddingUnchanged(t *testing.T) {
	for _, tc := range []struct{ size, child, pad int }{
		{200, 40, 10}, {201, 40, 10}, {200, 41, 10}, {201, 41, 7}, {10, 5, 0}, {30, 50, 4},
	} {
		got := axisAlignOffset(AlignCenter, tc.size, tc.child, tc.pad, tc.pad)
		if want := tc.size/2 - tc.child/2; got != want {
			t.Errorf("axisAlignOffset(center, size=%d, child=%d, pad=%d) = %d, want %d", tc.size, tc.child, tc.pad, got, want)
		}
	}
}
