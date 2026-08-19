package components

import "github.com/cedmundo/gooi/layout"

// Tab is one entry in a Tabs widget: a header label/value pair and the
// content shown while it's active.
type Tab struct {
	Value   string
	Label   string
	Content *layout.Box
}

type tabHeader struct {
	value string
	box   *layout.Box
}

// TabsState is the persistent-state pattern again: Active is read
// directly, mutated only through SetActive, which restyles headers, swaps
// content, and fires EventChange in one step.
type TabsState struct {
	Active string

	box     *layout.Box // the container returned to the caller - EventChange fires here, same convention as SelectState firing on trigger and CheckboxState firing on row (the exact Box the caller holds)
	content *layout.Box // holds exactly the active tab's Content as its one child
	headers []tabHeader
	tabs    []Tab
	style   Style
	queue   *layout.EventQueue
}

// SetActive is a no-op if value is already Active (same guard shape as
// RadioGroup.Select/CheckboxState.SetChecked). One combined pass over
// headers restyles each (active vs. Background/TextColor) and swaps
// content.Children to the matching tab.
func (s *TabsState) SetActive(value string) {
	if s.Active == value {
		return
	}
	s.Active = value
	for i, h := range s.headers {
		switch h.value {
		case value:
			h.box.Color = s.style.EffectiveActiveBackground()
			h.box.TextColor = s.style.EffectiveActiveTextColor()
			s.content.Children = []*layout.Box{s.tabs[i].Content}
		default:
			h.box.Color = s.style.Background
			h.box.TextColor = s.style.TextColor
		}
	}
	s.queue.PushEvent(layout.EventChange, s.box)
}

// Tabs returns the whole widget as one Box (header row over a content
// area - same single-box-return convention as Button/Checkbox/Select) and
// its TabsState. If initial doesn't match any tab's Value, tabs[0] is used
// instead - unlike Select (where an unmatched initial just leaves a
// literal string as the trigger label, a cosmetic gap), Tabs can't do the
// equivalent: no active tab would mean no content attached at all.
//
// Headers are click-only, no hover/press dynamics - reusing Button/
// wireInteractive isn't viable here: wireInteractive always reverts a
// box's color to the style's static Background on HoverLeave/PressUp,
// which would stomp the active tab's distinct persistent color the moment
// the pointer leaves it. Same accepted v1 simplification Checkbox/
// RadioButton already made for their own persistent state.
//
// Unlike Select, Tabs does NOT call MeasureLayout itself and takes no
// root/textEngine params: swapping content.Children can change size, but
// Tabs is a normal flow-nested component (unlike Select/Overlay, which
// structurally attach/detach under root and therefore own their own
// reflow) - the app calls its own root.MeasureLayout() after SetActive,
// exactly like every Checkbox/Button demo already does for any
// layout-affecting state change.
func Tabs(fonts *Fonts, queue *layout.EventQueue, tabs []Tab, initial string, style Style, onChange layout.Handler) (*layout.Box, *TabsState, error) {
	matched := false
	for _, t := range tabs {
		if t.Value == initial {
			matched = true
			break
		}
	}
	if !matched && len(tabs) > 0 {
		initial = tabs[0].Value
	}

	headerRow := &layout.Box{Name: "tabs-header", Flow: layout.FlowHorizontal}
	contentBox := &layout.Box{Name: "tabs-content"}
	box := &layout.Box{
		Name:     "tabs",
		Flow:     layout.FlowVertical,
		Children: []*layout.Box{headerRow, contentBox},
	}

	state := &TabsState{Active: initial, box: box, content: contentBox, tabs: tabs, style: style, queue: queue}

	for _, tab := range tabs {
		headerBox, err := buildTextBox(fonts, "tab-header-"+tab.Value, tab.Label, style)
		if err != nil {
			return nil, nil, err
		}
		headerBox.Padding = style.Padding
		state.headers = append(state.headers, tabHeader{value: tab.Value, box: headerBox})
		headerRow.Children = append(headerRow.Children, headerBox)

		queue.Register(headerBox, layout.EventClick, func(target *layout.Box, event layout.PointerEvent) error {
			state.SetActive(tab.Value)
			return nil
		})
	}

	// Style/attach the initial active tab directly rather than calling
	// state.SetActive(initial): that would either no-op against its own
	// guard (Active already equals initial) or fire a spurious EventChange
	// before the caller could even register onChange.
	for i, h := range state.headers {
		if h.value == initial {
			h.box.Color = style.EffectiveActiveBackground()
			h.box.TextColor = style.EffectiveActiveTextColor()
			contentBox.Children = []*layout.Box{tabs[i].Content}
		} else {
			h.box.Color = style.Background
			h.box.TextColor = style.TextColor
		}
	}

	if onChange != nil {
		queue.Register(box, layout.EventChange, onChange)
	}

	return box, state, nil
}
