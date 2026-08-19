package components

import (
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// MenuItem is one action row in a ContextMenu.
type MenuItem struct {
	Label   string
	OnClick layout.Handler
}

// ContextMenu registers anchor (pass root for "right-click anywhere", or a
// specific box to scope it) so that when the app feeds a right-click
// through queue.HandleContextMenu, an Overlay of Button-styled item rows
// opens at the click point (AtPoint - no anchor box to flip against, just
// the cursor). Selecting an item runs its own OnClick, then closes the
// menu. Returns the OverlayState in case the caller wants it (e.g. to
// close it programmatically elsewhere).
func ContextMenu(fonts *Fonts, queue *layout.EventQueue, root, anchor *layout.Box, textEngine *ttf.TextEngine, style Style, items []MenuItem) (*OverlayState, error) {
	menuBox := &layout.Box{
		Name:    "context-menu",
		Flow:    layout.FlowVertical,
		Color:   style.Background,
		Padding: style.Padding,
	}
	overlay := NewOverlay(root, queue, menuBox, 100)

	rows := make([]*layout.Box, len(items))
	for i, item := range items {
		item := item
		row, err := Button(fonts, queue, item.Label, style, func(target *layout.Box, event layout.PointerEvent) error {
			overlay.Close()
			if item.OnClick != nil {
				return item.OnClick(target, event)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		rows[i] = row
	}
	menuBox.Children = rows

	// No ignore list here (unlike Select's CloseOnOutsideClick(trigger)):
	// opening goes through EventContextMenu, a different EventKind than the
	// EventPressDown CloseOnOutsideClick listens to, so there's no
	// same-click race the way Select's own trigger button has - an
	// ordinary left-click anywhere, including back on the anchor region,
	// should dismiss the menu, which is correct, not a bug to guard
	// against. One accepted wrinkle: right-clicking an already-open menu's
	// own anchor again closes-then-reopens within the same frame
	// (CloseOnOutsideClick fires on the PressDown half of that same
	// right-click, then EventContextMenu reopens it right after) rather
	// than being a true no-op - net visible state is the same (still open,
	// repositioned to the new point), so left as-is.
	overlay.CloseOnOutsideClick()

	queue.Register(anchor, layout.EventContextMenu, func(target *layout.Box, event layout.PointerEvent) error {
		near, far := AtPoint(event.Point)
		overlay.OpenAt(textEngine, near, far)
		return nil
	})

	return overlay, nil
}
