package components

import "github.com/cedmundo/gooi/layout"

// IndicatorSize is the fixed footprint of a Checkbox/RadioButton indicator
// box (frame, border included).
const IndicatorSize = 18

// IndicatorBorder is frame's Padding on every side in toggleRowBoxes - since
// the engine has no border primitive yet (drawBox is flat-fill only), a
// "border" is faked by nesting fill inside frame and only showing frame's
// color around fill's edges.
const IndicatorBorder = 2

// toggleRowBoxes builds an indicator+text row shared by Checkbox and
// RadioButton, mirroring how iconLabelBoxes is shared by IconLabel/
// IconButton. frame fakes a border: it's a fixed IndicatorSize square
// colored style.TextColor, inset by IndicatorBorder padding around a single
// child, fill, which must stretch to fill that inset (a childless box
// otherwise fit-content-sizes to 0x0, not frame's content box) - the
// caller sets fill.Color for the unchecked/checked look and owns
// restyling it afterward. text: "" gives an indicator with no visible
// label, same convention as IconLabel.
func toggleRowBoxes(fonts *Fonts, name, text string, style Style) (row, frame, fill, label *layout.Box, err error) {
	label, err = buildTextBox(fonts, name+"-text", text, style)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	fill = &layout.Box{
		Name:        name + "-fill",
		Color:       style.Background,
		LineResize:  layout.ResizeStretch,
		CrossResize: layout.ResizeStretch,
	}

	frame = &layout.Box{
		Name:     name + "-frame",
		Color:    style.TextColor,
		MinSize:  layout.Vec2i{X: IndicatorSize, Y: IndicatorSize},
		MaxSize:  layout.Vec2i{X: IndicatorSize, Y: IndicatorSize},
		Padding:  layout.Rect4i{Top: IndicatorBorder, Bottom: IndicatorBorder, Left: IndicatorBorder, Right: IndicatorBorder},
		Children: []*layout.Box{fill},
	}

	row = &layout.Box{
		Name:       name,
		Flow:       layout.FlowHorizontal,
		CrossAlign: layout.AlignCenter,
		Gap:        IconGap,
		Children:   []*layout.Box{frame, label},
	}
	return row, frame, fill, label, nil
}
