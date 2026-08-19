package components

import "github.com/cedmundo/gooi/layout"

// Label returns a text-leaf Box styled from style. Structural properties a
// specific placement needs (MinSize/MaxSize, Overflow: OverflowWrap to
// enable wrapping, CrossResize, ...) aren't part of Style - set them on the
// returned Box directly, the same way cmd/example-layout's demo boxes are
// customized after construction.
func Label(fonts *Fonts, text string, style Style) (*layout.Box, error) {
	font, err := fonts.Get(style.FontPath, style.FontSize)
	if err != nil {
		return nil, err
	}
	return &layout.Box{
		Name:      "label",
		Text:      text,
		Font:      font,
		TextColor: style.TextColor,
		Color:     style.Background,
		Padding:   style.Padding,
	}, nil
}
