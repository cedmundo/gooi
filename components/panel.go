package components

import (
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// PanelState is a persistent overlay - the same *layout.Box instance is
// attached under root on open and detached on close, so it survives across
// opens/closes without being rebuilt. Unlike Checkbox/RadioGroup, opening a
// panel is a layout computation (where does it fit), not just a restyle -
// see OpenAt.
type PanelState struct {
	Open bool

	box, root *layout.Box
	queue     *layout.EventQueue
}

// NewPanel marks content as an absolutely-positioned overlay (PositionMode,
// AnchorX/AnchorY, ZIndex) but does not attach it to root yet - that only
// happens on the first OpenAt. zIndex should be higher than anything else
// under root so the panel paints on top and wins hit-testing first
// (paintOrder is shared by Render and HitTest, layout/box.go).
func NewPanel(root *layout.Box, queue *layout.EventQueue, content *layout.Box, zIndex int) *PanelState {
	content.PositionMode = layout.PositionAbsolute
	content.AnchorX = layout.AlignStart
	content.AnchorY = layout.AlignStart
	content.ZIndex = zIndex
	return &PanelState{box: content, root: root, queue: queue}
}

// OpenAt attaches the panel to root if not already open, then positions it
// so its near corner sits at near - flipping to align its far edge to far
// instead (and clamping into root's own padding box either way) if it
// wouldn't otherwise fit. near/far are the same point for a point-anchored
// panel (AtPoint - a context menu at the cursor has no opposite edge to
// flip against); for a box-anchored panel they come from AnchorBelow, so a
// horizontal flip aligns to the anchor's far edge rather than mirroring
// around its near edge, keeping a flipped dropdown lined up with its
// button instead of jumping to its opposite side.
//
// Needs textEngine to call root.MeasureLayout itself, twice: once
// (position-independent) to learn the panel's own Size before any
// placement decision can be made, then again after Offset is corrected so
// the real Position propagates. This is a deliberate deviation from every
// other component, where the app alone decides when to reflow (e.g.
// Checkbox never calls MeasureLayout, since toggling only recolors) -
// placement here genuinely is a layout computation, not a visual restyle.
func (p *PanelState) OpenAt(textEngine *ttf.TextEngine, near, far layout.Vec2i) {
	if !p.Open {
		p.root.Children = append(p.root.Children, p.box)
		p.Open = true
	}
	p.root.MeasureLayout(textEngine)

	nearX := p.root.Position.X + p.root.Padding.Left
	farX := p.root.Position.X + p.root.Size.X - p.root.Padding.Right
	nearY := p.root.Position.Y + p.root.Padding.Top
	farY := p.root.Position.Y + p.root.Size.Y - p.root.Padding.Bottom

	absX := near.X
	if absX+p.box.Size.X > farX {
		absX = far.X - p.box.Size.X
	}
	absX = clampInt(absX, nearX, farX-p.box.Size.X)

	absY := near.Y
	if absY+p.box.Size.Y > farY {
		absY = far.Y - p.box.Size.Y
	}
	absY = clampInt(absY, nearY, farY-p.box.Size.Y)

	p.box.Offset = layout.Vec2i{X: absX - nearX, Y: absY - nearY}
	p.root.MeasureLayout(textEngine)
	p.queue.PushEvent(layout.EventChange, p.box)
}

// Close detaches the panel from root. PositionAbsolute means this never
// perturbs root's flow layout (no relayout of siblings needed) - the same
// *layout.Box instance is kept and can reopen via OpenAt later without
// rebuilding it.
func (p *PanelState) Close() {
	if !p.Open {
		return
	}
	p.Open = false
	p.root.Children = removeBox(p.root.Children, p.box)
	p.queue.PushEvent(layout.EventChange, p.box)
}

// CloseOnOutsideClick registers a PressDown handler on root (via p's own
// stored queue, not a caller-supplied one - a second queue param would let
// a caller register against the wrong one with no visible symptom until
// nothing ever closes) that closes p whenever the click path includes
// neither p.box nor any box in ignore.
//
// Always pass the panel's anchor/trigger box as ignore: HandlePointerDown
// enqueues PressDown root-to-leaf and Dispatch drains FIFO, so root's
// PressDown handler (this one) always fires before any box further down
// the same path, including the anchor's own. Without excluding the anchor,
// a click meant to toggle the panel via the anchor's own handler would
// already observe it closed by this handler first and re-open instead of
// toggling shut.
func (p *PanelState) CloseOnOutsideClick(ignore ...*layout.Box) {
	p.queue.Register(p.root, layout.EventPressDown, func(target *layout.Box, event layout.PointerEvent) error {
		if !p.Open {
			return nil
		}
		for _, b := range event.Path {
			if b == p.box {
				return nil
			}
			for _, ig := range ignore {
				if b == ig {
					return nil
				}
			}
		}
		p.Close()
		return nil
	})
}

// AnchorBelow returns the (near, far) pair for OpenAt to open a panel
// flush under anchor: near is anchor's bottom-left corner (normal case,
// grows down+right), far is anchor's top-right corner (used if OpenAt must
// flip - aligns the panel's far edge to the anchor's far edge instead of
// mirroring around the same near point).
func AnchorBelow(anchor *layout.Box) (near, far layout.Vec2i) {
	near = layout.Vec2i{X: anchor.Position.X, Y: anchor.Position.Y + anchor.Size.Y}
	far = layout.Vec2i{X: anchor.Position.X + anchor.Size.X, Y: anchor.Position.Y}
	return near, far
}

// AtPoint collapses to a single point for OpenAt - the context-menu case,
// where near == far since a cursor has no opposite edge to align to; OpenAt
// still mirrors correctly around it when flipped.
func AtPoint(point layout.Vec2i) (near, far layout.Vec2i) {
	return point, point
}

// removeBox returns boxes with target filtered out - Close's detach step.
func removeBox(boxes []*layout.Box, target *layout.Box) []*layout.Box {
	out := boxes[:0:0]
	for _, b := range boxes {
		if b != target {
			out = append(out, b)
		}
	}
	return out
}

// clampInt clamps v into [lo, hi], falling back to lo if hi < lo - a panel
// bigger than root's own padding box on that axis, an accepted
// best-effort edge case rather than a hard failure.
func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return min(max(v, lo), hi)
}
