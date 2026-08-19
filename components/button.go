package components

import "github.com/cedmundo/gooi/layout"

// wireInteractive registers hover/press/click handlers against queue for
// hitBox (defines the interactive area HitTest sees), applying style's
// background states to bgBox and text-color states to textBox. For Button
// these are all the same box; for IconButton, hitBox/bgBox is the outer
// icon+text row and textBox is the inner label, so the whole row -icon
// included- is what's hoverable/pressable/clickable, while only the label
// actually recolors.
func wireInteractive(queue *layout.EventQueue, hitBox, bgBox, textBox *layout.Box, style Style, onClick layout.Handler) {
	// hovered is per-button state captured by the closures below, not a
	// Box field - PressUp needs it to decide whether to revert to hover or
	// normal colors; simpler than re-deriving it from PointerEvent.Path.
	hovered := false
	queue.Register(hitBox, layout.EventHoverEnter, func(target *layout.Box, event layout.PointerEvent) error {
		hovered = true
		bgBox.Color = style.EffectiveHoverBackground()
		textBox.TextColor = style.EffectiveHoverTextColor()
		return nil
	})
	queue.Register(hitBox, layout.EventHoverLeave, func(target *layout.Box, event layout.PointerEvent) error {
		hovered = false
		bgBox.Color = style.Background
		textBox.TextColor = style.TextColor
		return nil
	})
	queue.Register(hitBox, layout.EventPressDown, func(target *layout.Box, event layout.PointerEvent) error {
		bgBox.Color = style.EffectivePressedBackground()
		textBox.TextColor = style.EffectivePressedTextColor()
		return nil
	})
	queue.Register(hitBox, layout.EventPressUp, func(target *layout.Box, event layout.PointerEvent) error {
		if hovered {
			bgBox.Color = style.EffectiveHoverBackground()
			textBox.TextColor = style.EffectiveHoverTextColor()
		} else {
			bgBox.Color = style.Background
			textBox.TextColor = style.TextColor
		}
		return nil
	})
	if onClick != nil {
		queue.Register(hitBox, layout.EventClick, onClick)
	}
}

// Button returns an interactive text Box registered against queue: hovering
// swaps to style's effective hover colors, holding it down swaps to the
// effective pressed colors, and releasing reverts to hover (if the pointer
// is still over the button) or normal otherwise. onClick, if non-nil, is
// registered as the EventClick handler - nil is valid, for a
// pressable-looking box with no action wired up yet.
//
// Structural properties (MinSize/MaxSize/etc.) aren't part of Style - set
// them on the returned Box directly, same convention Label documents.
func Button(fonts *Fonts, queue *layout.EventQueue, text string, style Style, onClick layout.Handler) (*layout.Box, error) {
	box, err := buildTextBox(fonts, "button", text, style)
	if err != nil {
		return nil, err
	}
	box.Color = style.Background
	box.Padding = style.Padding

	wireInteractive(queue, box, box, box, style, onClick)

	return box, nil
}
