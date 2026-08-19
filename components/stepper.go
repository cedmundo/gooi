package components

import "github.com/cedmundo/gooi/layout"

// StepperState is the persistent-state pattern again: Value is read
// directly, mutated only through Next/Prev (which both route through
// setIndex), firing EventChange on real change only.
type StepperState struct {
	Value string

	box     *layout.Box // the row returned to the caller - EventChange fires here
	label   *layout.Box
	index   int
	options []SelectOption
	queue   *layout.EventQueue
}

func (s *StepperState) setIndex(i int) {
	if i == s.index {
		return
	}
	s.index = i
	s.Value = s.options[i].Value
	s.label.Text = s.options[i].Label
	s.queue.PushEvent(layout.EventChange, s.box)
}

// Next/Prev wrap around (modulo arithmetic) rather than clamping at the
// ends - there's no natural min/max for an arbitrary option set the way
// there is for a numeric spinner, and wrapping is the more common pattern
// for "cycle through a finite set" UIs (the classic settings-menu
// [<][Text][>] this is modeled on). A single-option list is a natural
// no-op: (0+1)%1 == 0, so setIndex's own guard skips firing EventChange.
func (s *StepperState) Next() { s.setIndex((s.index + 1) % len(s.options)) }
func (s *StepperState) Prev() { s.setIndex((s.index - 1 + len(s.options)) % len(s.options)) }

// Stepper returns the whole widget as one Box (prev arrow, label, next
// arrow in a row - same single-box-return convention as Button/Checkbox/
// Tabs) and its StepperState. options must be non-empty (same unenforced
// precondition Tabs/RadioGroup already have for their own option/tab
// lists - not defensively validated). If initial doesn't match any
// option's Value, index 0 is used.
//
// Arrows are plain Button calls ("<"/">" text, same style as everything
// else) - no bespoke click wiring needed, unlike Tabs' headers, since
// there's no persistent per-arrow color to protect from wireInteractive's
// hover/press revert. The center label is a plain Label (non-interactive),
// sharing style.Background with the arrows so the row reads as one
// cohesive bar.
//
// Like Tabs, Stepper takes no root/textEngine and never calls
// MeasureLayout itself - it's a normal flow-nested component (no Overlay
// involved), so the app calls its own root.MeasureLayout() after
// Next/Prev, same as every other non-Overlay component's demo already
// does for a layout-affecting change (the label's Text, and therefore
// size, changes on every step).
func Stepper(fonts *Fonts, queue *layout.EventQueue, options []SelectOption, initial string, style Style, onChange layout.Handler) (*layout.Box, *StepperState, error) {
	index := 0
	for i, opt := range options {
		if opt.Value == initial {
			index = i
			break
		}
	}

	label, err := Label(fonts, options[index].Label, style)
	if err != nil {
		return nil, nil, err
	}

	state := &StepperState{Value: options[index].Value, label: label, index: index, options: options, queue: queue}

	prev, err := Button(fonts, queue, "<", style, func(target *layout.Box, event layout.PointerEvent) error {
		state.Prev()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	next, err := Button(fonts, queue, ">", style, func(target *layout.Box, event layout.PointerEvent) error {
		state.Next()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	box := &layout.Box{
		Name:       "stepper",
		Flow:       layout.FlowHorizontal,
		CrossAlign: layout.AlignCenter,
		Children:   []*layout.Box{prev, label, next},
	}
	state.box = box

	if onChange != nil {
		queue.Register(box, layout.EventChange, onChange)
	}

	return box, state, nil
}
