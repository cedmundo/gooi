package components

import "github.com/cedmundo/gooi/layout"

// IconButton is IconLabel wired for interaction the same way Button wires
// Label: the whole icon+text row (not just the label) is what's
// hoverable/pressable/clickable, since it's registered as
// wireInteractive's hitBox. Only the label recolors on state changes - the
// icon itself has no tint support (drawImage/tex.frag.hlsl sample it
// as-is). onClick, if non-nil, is registered as the EventClick handler.
func IconButton(fonts *Fonts, icons *Icons, queue *layout.EventQueue, iconPath string, iconSize layout.Vec2i, text string, style Style, onClick layout.Handler) (*layout.Box, error) {
	row, _, label, err := iconLabelBoxes(fonts, icons, iconPath, iconSize, text, style)
	if err != nil {
		return nil, err
	}
	wireInteractive(queue, row, row, label, style, onClick)
	return row, nil
}
