package components

import "github.com/cedmundo/gooi/layout"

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
	font, err := fonts.Get(style.FontPath, style.FontSize)
	if err != nil {
		return nil, err
	}
	box := &layout.Box{
		Name:      "button",
		Text:      text,
		Font:      font,
		TextColor: style.TextColor,
		Color:     style.Background,
		Padding:   style.Padding,
	}

	// hovered is per-button state captured by the closures below, not a
	// Box field - PressUp needs it to decide whether to revert to hover or
	// normal colors; simpler than re-deriving it from PointerEvent.Path.
	hovered := false
	queue.Register(box, layout.EventHoverEnter, func(target *layout.Box, event layout.PointerEvent) error {
		hovered = true
		target.Color = style.EffectiveHoverBackground()
		target.TextColor = style.EffectiveHoverTextColor()
		return nil
	})
	queue.Register(box, layout.EventHoverLeave, func(target *layout.Box, event layout.PointerEvent) error {
		hovered = false
		target.Color = style.Background
		target.TextColor = style.TextColor
		return nil
	})
	queue.Register(box, layout.EventPressDown, func(target *layout.Box, event layout.PointerEvent) error {
		target.Color = style.EffectivePressedBackground()
		target.TextColor = style.EffectivePressedTextColor()
		return nil
	})
	queue.Register(box, layout.EventPressUp, func(target *layout.Box, event layout.PointerEvent) error {
		if hovered {
			target.Color = style.EffectiveHoverBackground()
			target.TextColor = style.EffectiveHoverTextColor()
		} else {
			target.Color = style.Background
			target.TextColor = style.TextColor
		}
		return nil
	})
	if onClick != nil {
		queue.Register(box, layout.EventClick, onClick)
	}

	return box, nil
}
