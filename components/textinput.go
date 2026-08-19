package components

import (
	"unicode/utf8"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// TextInputState is the persistent-state pattern again: Value is read
// directly, mutated only through the internal insert/handleKey helpers
// (wired to EventTextInput/EventKeyDown at construction), which keep the
// displayed text, the caret's screen position, and EventChange all in
// sync in one step.
type TextInputState struct {
	Value string

	caret      int         // byte offset into Value
	box        *layout.Box // wrapper returned to the caller - EventChange fires here
	textLabel  *layout.Box // text leaf, child of box - shows Value verbatim
	caretBox   *layout.Box // thin filled Box, PositionAbsolute sibling of textLabel under box
	root       *layout.Box
	queue      *layout.EventQueue
	textEngine *ttf.TextEngine
	window     *sdl.Window
	style      Style
}

// reposition re-measures and moves caretBox to the current caret index -
// needed after every focus, edit, or pure caret move (Left/Right/Home/
// End). Two MeasureLayout calls, same "learn geometry, fix an Offset,
// measure again so it propagates" shape Overlay.OpenAt already uses: the
// first makes ttfText.SetString pick up any text change and Position
// current before CaretOffset can be trusted; the second propagates the
// Offset just set into caretBox.Position for this frame's render/hit-test.
//
// Known, accepted cost: this walks the whole tree from root twice per
// keystroke, not just this widget's own subtree - fine at this project's
// UI scale (matches Overlay's own per-open cost), but a candidate for a
// future optimization (measuring only the input's own subtree, or
// skipping the second pass when nothing changed) if a real app's tree
// ever gets large enough for it to matter.
func (s *TextInputState) reposition() {
	s.root.MeasureLayout(s.textEngine)
	if pos, ok := s.textLabel.CaretOffset(s.caret); ok {
		s.caretBox.Offset = layout.Vec2i{
			X: pos.X - s.box.Position.X - s.box.Padding.Left,
			Y: pos.Y - s.box.Position.Y - s.box.Padding.Top,
		}
	}
	s.root.MeasureLayout(s.textEngine)
}

// commit is reposition plus firing EventChange - for edits that actually
// changed Value, not a pure caret move.
func (s *TextInputState) commit() {
	s.reposition()
	s.queue.PushEvent(layout.EventChange, s.box)
}

// insert splices text into Value at the caret and advances past it.
func (s *TextInputState) insert(text string) {
	if text == "" {
		return
	}
	s.Value = s.Value[:s.caret] + text + s.Value[s.caret:]
	s.caret += len(text)
	s.textLabel.Text = s.Value
	s.commit()
}

// handleKey applies one control key. Backspace/Delete/Left/Right are
// UTF-8 rune-aware (utf8.DecodeLastRuneInString/DecodeRuneInString step by
// rune, not byte, so a multi-byte character can't be split/corrupted).
// Enter and Escape both just blur in v1 - no revert-on-Escape (would need
// snapshotting the pre-focus value, deferred), no multi-line handling
// (single-line only).
func (s *TextInputState) handleKey(key layout.Key) {
	switch key {
	case layout.KeyBackspace:
		if s.caret == 0 {
			return
		}
		_, size := utf8.DecodeLastRuneInString(s.Value[:s.caret])
		s.Value = s.Value[:s.caret-size] + s.Value[s.caret:]
		s.caret -= size
		s.textLabel.Text = s.Value
		s.commit()
	case layout.KeyDelete:
		if s.caret >= len(s.Value) {
			return
		}
		_, size := utf8.DecodeRuneInString(s.Value[s.caret:])
		s.Value = s.Value[:s.caret] + s.Value[s.caret+size:]
		s.textLabel.Text = s.Value
		s.commit()
	case layout.KeyLeft:
		if s.caret == 0 {
			return
		}
		_, size := utf8.DecodeLastRuneInString(s.Value[:s.caret])
		s.caret -= size
		s.reposition()
	case layout.KeyRight:
		if s.caret >= len(s.Value) {
			return
		}
		_, size := utf8.DecodeRuneInString(s.Value[s.caret:])
		s.caret += size
		s.reposition()
	case layout.KeyHome:
		s.caret = 0
		s.reposition()
	case layout.KeyEnd:
		s.caret = len(s.Value)
		s.reposition()
	case layout.KeyEnter, layout.KeyEscape:
		s.queue.Focus(nil)
	}
}

// TextInput returns the whole widget as one Box (a text leaf plus, while
// focused, a caret sibling positioned via CaretOffset - same single-box-
// return convention as Button/Checkbox/Select) and its TextInputState.
// root is needed for the same reason Select needs it: reposition's
// two-pass MeasureLayout has to run from the true root, not just this
// widget's own subtree. window is a new kind of dependency no other
// component needs - SDL3 requires window.StartTextInput()/StopTextInput()
// for EVENT_TEXT_INPUT to fire at all, and forgetting it is an easy,
// silent footgun, so TextInput calls it itself on focus/blur rather than
// leaving it to the app to remember (components/icons.go already imports
// sdl directly when necessary, so this isn't a new precedent).
func TextInput(fonts *Fonts, queue *layout.EventQueue, root *layout.Box, textEngine *ttf.TextEngine, window *sdl.Window, initial string, style Style, onChange layout.Handler) (*layout.Box, *TextInputState, error) {
	textLabel, err := Label(fonts, initial, style)
	if err != nil {
		return nil, nil, err
	}

	caretHeight := int(style.FontSize)
	if caretHeight <= 0 {
		caretHeight = 16
	}
	caretBox := &layout.Box{
		Name:         "textinput-caret",
		Color:        style.EffectiveFocusTextColor(),
		PositionMode: layout.PositionAbsolute,
		AnchorX:      layout.AlignStart,
		AnchorY:      layout.AlignStart,
		MinSize:      layout.Vec2i{X: 2, Y: caretHeight},
		MaxSize:      layout.Vec2i{X: 2, Y: caretHeight},
	}

	box := &layout.Box{
		Name:     "textinput",
		Flow:     layout.FlowHorizontal,
		Children: []*layout.Box{textLabel},
	}

	state := &TextInputState{
		Value: initial, caret: len(initial),
		box: box, textLabel: textLabel, caretBox: caretBox,
		root: root, queue: queue, textEngine: textEngine, window: window, style: style,
	}

	queue.Register(box, layout.EventClick, func(target *layout.Box, event layout.PointerEvent) error {
		queue.Focus(box)
		return nil
	})

	queue.Register(box, layout.EventFocus, func(target *layout.Box, event layout.PointerEvent) error {
		textLabel.Color = style.EffectiveFocusBackground()
		textLabel.TextColor = style.EffectiveFocusTextColor()
		state.caret = len(state.Value)
		box.Children = append(box.Children, caretBox)
		_ = window.StartTextInput()
		state.reposition()
		return nil
	})

	queue.Register(box, layout.EventBlur, func(target *layout.Box, event layout.PointerEvent) error {
		textLabel.Color = style.Background
		textLabel.TextColor = style.TextColor
		box.Children = removeBox(box.Children, caretBox)
		_ = window.StopTextInput()
		return nil
	})

	queue.Register(box, layout.EventTextInput, func(target *layout.Box, event layout.PointerEvent) error {
		state.insert(event.Text)
		return nil
	})

	queue.Register(box, layout.EventKeyDown, func(target *layout.Box, event layout.PointerEvent) error {
		state.handleKey(event.Key)
		return nil
	})

	if onChange != nil {
		queue.Register(box, layout.EventChange, onChange)
	}

	return box, state, nil
}
