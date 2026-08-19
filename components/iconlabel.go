package components

import "github.com/cedmundo/gooi/layout"

// IconGap is the default spacing between an icon and its label in
// IconLabel/IconButton.
const IconGap = 8

// iconLabelBoxes builds an icon+text row and returns the row along with its
// two children individually, so IconButton can wire interactivity against
// the row and label without reaching into row.Children by index.
func iconLabelBoxes(fonts *Fonts, icons *Icons, iconPath string, iconSize layout.Vec2i, text string, style Style) (row, icon, label *layout.Box, err error) {
	texture, textureSize, err := icons.Get(iconPath)
	if err != nil {
		return nil, nil, nil, err
	}
	label, err = buildTextBox(fonts, "icon-label-text", text, style)
	if err != nil {
		return nil, nil, nil, err
	}

	icon = &layout.Box{
		Name:           "icon",
		GPUTexture:     texture,
		GPUTextureSize: textureSize,
		MaxSize:        iconSize,
	}

	row = &layout.Box{
		Name:       "icon-label",
		Flow:       layout.FlowHorizontal,
		CrossAlign: layout.AlignCenter,
		Gap:        IconGap,
		Color:      style.Background,
		Padding:    style.Padding,
		Children:   []*layout.Box{icon, label},
	}
	return row, icon, label, nil
}

// IconLabel returns a horizontal icon+text Box, both vertically centered,
// with style's Background/Padding applied to the pair as a whole (not to
// the label alone - the icon isn't left outside a colored/padded pill).
// iconSize caps the icon's displayed size (MaxSize). Pass text: "" for an
// icon with no label.
func IconLabel(fonts *Fonts, icons *Icons, iconPath string, iconSize layout.Vec2i, text string, style Style) (*layout.Box, error) {
	row, _, _, err := iconLabelBoxes(fonts, icons, iconPath, iconSize, text, style)
	return row, err
}
