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
	// interactive states (e.g. a future Button, driven by Box.HitTest) - an
	// unset (zero-alpha) override falls back to Background. Label ignores
	// both.
	Background        layout.Color
	HoverBackground   layout.Color
	PressedBackground layout.Color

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
