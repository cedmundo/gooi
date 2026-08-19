package components

import (
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// SelectOption is one choice in a Select's dropdown.
type SelectOption struct {
	Value, Label string
}

// SelectState is the persistent-state pattern from CheckboxState/RadioGroup
// again: Value is read directly; mutated only through selectValue (an
// option row's own click handler), which updates the trigger's displayed
// text, closes the dropdown, reflows, and fires EventChange - so pointer-
// driven and app-driven changes can't desync. Stores root/queue/textEngine
// itself rather than reaching into OverlayState's (same-package but still
// conceptually private) fields - matches this codebase's existing
// preference for small, self-contained state structs over composing
// through another type's internals.
type SelectState struct {
	Value string

	trigger    *layout.Box
	overlay    *OverlayState
	options    []SelectOption
	root       *layout.Box
	queue      *layout.EventQueue
	textEngine *ttf.TextEngine
}

// selectValue is the single path both an option row's click and (were it
// ever exposed) an app-driven change would go through, keeping the
// trigger's text, the dropdown's open state, and the EventChange
// notification all in sync.
func (s *SelectState) selectValue(value string) {
	for _, opt := range s.options {
		if opt.Value == value {
			s.Value = value
			s.trigger.Text = opt.Label
			break
		}
	}
	s.overlay.Close()
	s.root.MeasureLayout(s.textEngine) // trigger.Text changed size; no flip
	// decision needed here (unlike OpenAt), so one call suffices
	s.queue.PushEvent(layout.EventChange, s.trigger)
}

// Select returns the trigger Box (place it in flow like any other
// component) and its SelectState. Clicking the trigger opens/closes a
// dropdown of options positioned via AnchorBelow; clicking an option
// selects it. root is needed (unlike Button/Checkbox) because Select
// secretly composes Overlay, which always attaches under root, not under
// Select's own layout parent - the first component with this shape.
// onChange, if non-nil, is registered as the trigger's EventChange
// handler, same convenience pattern as Button's onClick.
func Select(fonts *Fonts, queue *layout.EventQueue, root *layout.Box, textEngine *ttf.TextEngine, options []SelectOption, initial string, style Style, onChange layout.Handler) (*layout.Box, *SelectState, error) {
	initialLabel := initial
	for _, opt := range options {
		if opt.Value == initial {
			initialLabel = opt.Label
			break
		}
	}

	state := &SelectState{Value: initial, options: options, root: root, queue: queue, textEngine: textEngine}

	var trigger *layout.Box
	trigger, err := Button(fonts, queue, initialLabel, style, func(target *layout.Box, event layout.PointerEvent) error {
		if state.overlay.Open {
			state.overlay.Close()
		} else {
			near, far := AnchorBelow(trigger)
			state.overlay.OpenAt(textEngine, near, far)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	state.trigger = trigger

	menuBox := &layout.Box{
		Name:    "select-menu",
		Flow:    layout.FlowVertical,
		Color:   style.Background,
		Padding: style.Padding,
	}
	state.overlay = NewOverlay(root, queue, menuBox, 100)

	rows := make([]*layout.Box, len(options))
	for i, opt := range options {
		opt := opt
		row, err := Button(fonts, queue, opt.Label, style, func(target *layout.Box, event layout.PointerEvent) error {
			state.selectValue(opt.Value)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		rows[i] = row
	}
	menuBox.Children = rows

	// trigger must be excluded here: opening goes through the trigger's own
	// EventClick, the same EventPressDown-adjacent pipeline
	// CloseOnOutsideClick listens to on root, so without this exclusion a
	// click meant to toggle it closed via the trigger's own handler would
	// already observe it closed by the outside-click handler first and
	// re-open instead of toggling shut.
	state.overlay.CloseOnOutsideClick(trigger)

	if onChange != nil {
		queue.Register(trigger, layout.EventChange, onChange)
	}

	return trigger, state, nil
}
