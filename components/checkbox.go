package components

import "github.com/cedmundo/gooi/layout"

// CheckboxState is Checkbox's persistent (not transient like Button's
// hover/press) state - returned alongside its Box so the app can read
// Checked at any time. Mutate only through SetChecked, never by assigning
// Checked directly: a direct write desyncs the indicator's fill color and
// never fires EventChange.
type CheckboxState struct {
	Checked bool

	row, fill *layout.Box
	style     Style
	queue     *layout.EventQueue
}

// SetChecked updates Checked, restyles the indicator's fill to match, and -
// if the value actually changed - fires EventChange on the checkbox's row.
// This is the single path both the click handler and external callers go
// through, so pointer-driven and app-driven changes stay in sync the same
// way.
func (s *CheckboxState) SetChecked(v bool) {
	if s.Checked == v {
		return
	}
	s.Checked = v
	s.restyle()
	s.queue.PushEvent(layout.EventChange, s.row)
}

func (s *CheckboxState) restyle() {
	if s.Checked {
		s.fill.Color = s.style.EffectiveCheckColor()
	} else {
		s.fill.Color = s.style.Background
	}
}

// Checkbox returns an interactive indicator+text Box and its CheckboxState.
// Clicking anywhere in the row (indicator or text, same whole-row hit area
// IconButton wires) toggles Checked. onChange, if non-nil, is registered as
// the EventChange handler on the row - nil is valid, for a checkbox the app
// only ever polls via CheckboxState.Checked.
func Checkbox(fonts *Fonts, queue *layout.EventQueue, text string, style Style, initial bool, onChange layout.Handler) (*layout.Box, *CheckboxState, error) {
	row, _, fill, _, err := toggleRowBoxes(fonts, "checkbox", text, style)
	if err != nil {
		return nil, nil, err
	}

	state := &CheckboxState{Checked: initial, row: row, fill: fill, style: style, queue: queue}
	state.restyle()

	queue.Register(row, layout.EventClick, func(target *layout.Box, event layout.PointerEvent) error {
		state.SetChecked(!state.Checked)
		return nil
	})
	if onChange != nil {
		queue.Register(row, layout.EventChange, onChange)
	}

	return row, state, nil
}
