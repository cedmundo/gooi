package components

import "github.com/cedmundo/gooi/layout"

// buildTextBox creates a bare text box from style's Font/TextColor only -
// no Background/Padding. Shared by Label (which applies Background/Padding
// to itself, since it's a single-box component) and IconLabel/IconButton
// (which apply them to an outer row instead, since the text sits alongside
// an icon).
func buildTextBox(fonts *Fonts, name, text string, style Style) (*layout.Box, error) {
	font, err := fonts.Get(style.FontPath, style.FontSize)
	if err != nil {
		return nil, err
	}
	return &layout.Box{
		Name:      name,
		Text:      text,
		Font:      font,
		TextColor: style.TextColor,
	}, nil
}

// Label returns a text-leaf Box styled from style. Structural properties a
// specific placement needs (MinSize/MaxSize, Overflow: OverflowWrap to
// enable wrapping, CrossResize, ...) aren't part of Style - set them on the
// returned Box directly, the same way cmd/example-layout's demo boxes are
// customized after construction.
func Label(fonts *Fonts, text string, style Style) (*layout.Box, error) {
	box, err := buildTextBox(fonts, "label", text, style)
	if err != nil {
		return nil, err
	}
	box.Color = style.Background
	box.Padding = style.Padding
	return box, nil
}
