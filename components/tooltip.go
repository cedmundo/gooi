package components

import (
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// Tooltip registers anchor's hover to show a small text bubble via an
// Overlay, positioned below anchor via AnchorBelow (OpenAt's flip/clamp
// handles running out of room). Closes when the pointer leaves BOTH
// anchor and the tooltip bubble itself, not just anchor's own HoverLeave -
// see closeUnlessHoveringEither. Deliberately no CloseOnOutsideClick
// (unlike Select/ContextMenu): a click elsewhere doesn't mean "stopped
// hovering," hover state alone owns this widget's lifecycle. Returns the
// OverlayState with no TooltipState wrapper, same rationale as
// ContextMenu - there's no persistent value here worth its own state
// struct.
//
// Known v1 gap: no hover-delay/dwell timer before showing - EventQueue has
// no timer/scheduling concept at all yet, so this would need new plumbing
// (like EventContextMenu needed for right-click) rather than a tweak here.
// Shows/hides immediately on hover enter/leave instead.
func Tooltip(fonts *Fonts, queue *layout.EventQueue, root, anchor *layout.Box, textEngine *ttf.TextEngine, text string, style Style) (*OverlayState, error) {
	box, err := buildTextBox(fonts, "tooltip", text, style)
	if err != nil {
		return nil, err
	}
	box.Color = style.Background
	box.Padding = style.Padding

	overlay := NewOverlay(root, queue, box, 100) // same zIndex Select/ContextMenu use - fine to coexist, sort.SliceStable ties break by registration order

	// closeUnlessHoveringEither only closes if the pointer's current path
	// (Path reflects the NEW hit result at the moment this HoverLeave
	// fires, not the box that's leaving) includes neither anchor nor the
	// tooltip box itself - so crossing directly from one onto the other
	// never closes it, only actually leaving both does.
	closeUnlessHoveringEither := func(target *layout.Box, event layout.PointerEvent) error {
		for _, b := range event.Path {
			if b == box || b == anchor {
				return nil
			}
		}
		overlay.Close()
		return nil
	}

	queue.Register(anchor, layout.EventHoverEnter, func(target *layout.Box, event layout.PointerEvent) error {
		near, far := AnchorBelow(anchor)
		overlay.OpenAt(textEngine, near, far)
		return nil
	})
	queue.Register(anchor, layout.EventHoverLeave, closeUnlessHoveringEither)
	queue.Register(box, layout.EventHoverLeave, closeUnlessHoveringEither)

	return overlay, nil
}
