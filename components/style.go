package components

import "github.com/cedmundo/gooi/layout"

// Style is the shared, reusable set of visual properties this package's
// component constructors draw from - build one as an app's "theme" and pass
// it to every component that needs one.
type Style struct {
	FontPath string
	FontSize float32

	TextColor layout.Color

	// Background is a component's normal fill. HoverBackground/
	// PressedBackground are optional overrides for components with
	// interactive states (e.g. Button, driven by Box.HitTest via an
	// EventQueue) - an unset (zero-alpha) override falls back to
	// Background. HoverTextColor/PressedTextColor are TextColor's
	// counterpart, same fallback convention. Label ignores all four state
	// fields; Button uses all four.
	Background        layout.Color
	HoverBackground   layout.Color
	PressedBackground layout.Color

	HoverTextColor   layout.Color
	PressedTextColor layout.Color

	// CheckColor is the checked-state fill for Checkbox/RadioButton
	// indicators - same zero-alpha-means-unset convention as the other
	// state colors, falling back to TextColor via EffectiveCheckColor.
	CheckColor layout.Color

	// ActiveBackground/ActiveTextColor are Tabs' active-header colors, same
	// zero-alpha-means-unset convention, falling back to Background/
	// TextColor via EffectiveActiveBackground/EffectiveActiveTextColor.
	ActiveBackground layout.Color
	ActiveTextColor  layout.Color

	// FocusBackground/FocusTextColor are TextInput's focused-state colors,
	// same zero-alpha-means-unset convention, falling back to Background/
	// TextColor via EffectiveFocusBackground/EffectiveFocusTextColor.
	FocusBackground layout.Color
	FocusTextColor  layout.Color

	Padding layout.Rect4i
}

// EffectiveHoverBackground/EffectivePressedBackground resolve the
// zero-means-unset convention described on Style.
func (s Style) EffectiveHoverBackground() layout.Color {
	if s.HoverBackground.A == 0 {
		return s.Background
	}
	return s.HoverBackground
}

func (s Style) EffectivePressedBackground() layout.Color {
	if s.PressedBackground.A == 0 {
		return s.Background
	}
	return s.PressedBackground
}

// EffectiveHoverTextColor/EffectivePressedTextColor are
// EffectiveHoverBackground/EffectivePressedBackground's counterpart for
// TextColor.
func (s Style) EffectiveHoverTextColor() layout.Color {
	if s.HoverTextColor.A == 0 {
		return s.TextColor
	}
	return s.HoverTextColor
}

func (s Style) EffectivePressedTextColor() layout.Color {
	if s.PressedTextColor.A == 0 {
		return s.TextColor
	}
	return s.PressedTextColor
}

// EffectiveCheckColor resolves CheckColor's zero-means-unset convention,
// falling back to TextColor.
func (s Style) EffectiveCheckColor() layout.Color {
	if s.CheckColor.A == 0 {
		return s.TextColor
	}
	return s.CheckColor
}

// EffectiveActiveBackground/EffectiveActiveTextColor resolve
// ActiveBackground/ActiveTextColor's zero-means-unset convention, falling
// back to Background/TextColor.
func (s Style) EffectiveActiveBackground() layout.Color {
	if s.ActiveBackground.A == 0 {
		return s.Background
	}
	return s.ActiveBackground
}

func (s Style) EffectiveActiveTextColor() layout.Color {
	if s.ActiveTextColor.A == 0 {
		return s.TextColor
	}
	return s.ActiveTextColor
}

// EffectiveFocusBackground/EffectiveFocusTextColor resolve
// FocusBackground/FocusTextColor's zero-means-unset convention, falling
// back to Background/TextColor.
func (s Style) EffectiveFocusBackground() layout.Color {
	if s.FocusBackground.A == 0 {
		return s.Background
	}
	return s.FocusBackground
}

func (s Style) EffectiveFocusTextColor() layout.Color {
	if s.FocusTextColor.A == 0 {
		return s.TextColor
	}
	return s.FocusTextColor
}
