package components

import "github.com/cedmundo/gooi/layout"

// radioFillInset is extra Margin (on top of toggleRowBoxes' IndicatorBorder)
// applied to a RadioButton's fill box - purely cosmetic, so a checked radio
// reads as a smaller centered dot rather than Checkbox's flush-filled
// square, given both currently share the exact same square frame (no
// circle primitive yet).
const radioFillInset = 3

type radioMember struct {
	value     string
	row, fill *layout.Box
	style     Style
}

// RadioGroup coordinates exclusivity across a set of RadioButtons: at most
// one member's value is Selected at a time. Unlike Checkbox/Button, it owns
// the *layout.EventQueue itself (passed once, at NewRadioGroup) rather than
// taking one per RadioButton call - the group, not any single button, is
// what's responsible for interactivity here, since selecting one member
// must also un-select whichever other member was previously selected.
type RadioGroup struct {
	Selected string

	queue   *layout.EventQueue
	members []*radioMember
}

// NewRadioGroup creates a RadioGroup whose RadioButtons dispatch through
// queue. initial is the value considered selected before any click -
// "" is valid, for a group that starts with nothing chosen.
func NewRadioGroup(queue *layout.EventQueue, initial string) *RadioGroup {
	return &RadioGroup{Selected: initial, queue: queue}
}

// Select changes which value is selected, restyling every member's fill to
// match and firing EventChange on whichever member rows actually changed
// state (the newly-selected row, then the previously-selected row - same
// both-sides-of-the-transition shape HoverEnter/HoverLeave already use for
// hover). A value already selected is a no-op, same as CheckboxState.
// SetChecked's no-op-on-unchanged-value guard.
func (g *RadioGroup) Select(value string) {
	if g.Selected == value {
		return
	}
	previous := g.Selected
	g.Selected = value
	for _, m := range g.members {
		switch m.value {
		case value:
			m.fill.Color = m.style.EffectiveCheckColor()
			g.queue.PushEvent(layout.EventChange, m.row)
		case previous:
			m.fill.Color = m.style.Background
			g.queue.PushEvent(layout.EventChange, m.row)
		}
	}
}

// RadioButton returns an interactive indicator+text Box registered as a
// member of g: clicking it calls g.Select(value). onChange, if non-nil, is
// registered as this button's own EventChange handler - fires only when
// this particular button's checked state flips, not for every Select call
// on the group.
func (g *RadioGroup) RadioButton(fonts *Fonts, text, value string, style Style, onChange layout.Handler) (*layout.Box, error) {
	row, _, fill, _, err := toggleRowBoxes(fonts, "radio", text, style)
	if err != nil {
		return nil, err
	}
	fill.Margin = layout.Rect4i{Top: radioFillInset, Bottom: radioFillInset, Left: radioFillInset, Right: radioFillInset}

	member := &radioMember{value: value, row: row, fill: fill, style: style}
	if value == g.Selected {
		fill.Color = style.EffectiveCheckColor()
	} else {
		fill.Color = style.Background
	}
	g.members = append(g.members, member)

	g.queue.Register(row, layout.EventClick, func(target *layout.Box, event layout.PointerEvent) error {
		g.Select(value)
		return nil
	})
	if onChange != nil {
		g.queue.Register(row, layout.EventChange, onChange)
	}

	return row, nil
}
