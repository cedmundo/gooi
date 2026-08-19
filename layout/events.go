package layout

import "fmt"

// EventKind identifies the kind of pointer event a Handler can subscribe
// to. Bit-flag-shaped so Register/PushEvent could accept an OR'd set of
// kinds later without an API change, even though every event fired today
// carries exactly one kind.
type EventKind uint

const (
	EventHoverEnter EventKind = 1 << iota
	EventHoverLeave
	EventPressDown
	EventPressUp
	EventClick
	EventChange
	EventContextMenu
	EventFocus
	EventBlur
	EventTextInput
	EventKeyDown
	EventCustom
)

// Key identifies the small set of non-printable keys a text-editing
// component cares about - deliberately not a full scancode/keycode table.
// Kept SDL-free on purpose: events.go/events_test.go are the only layout
// files with zero go-sdl3 dependency, which is what keeps EventQueue
// unit-testable without cgo - the app translates from sdl.Keycode via a
// small switch (see cmd/component-textinput-example), not the engine.
type Key int

const (
	KeyBackspace Key = iota
	KeyDelete
	KeyLeft
	KeyRight
	KeyHome
	KeyEnd
	KeyEnter
	KeyEscape
)

// PointerEvent is what a Handler receives. Target is the Box the handler
// was registered against; Path is the full HitTest result at the moment
// this event was generated (nil for a PushEvent-originated event, which
// isn't tied to a hit-test) so a handler can inspect siblings/ancestors;
// Queue lets a handler push further events (see PushEvent). Text/Key are
// only meaningful for EventTextInput/EventKeyDown respectively, same as
// Point/Path are meaningless for EventChange/EventCustom already.
type PointerEvent struct {
	Kind   EventKind
	Target *Box
	Point  Vec2i
	Path   []*Box
	Text   string
	Key    Key
	Queue  *EventQueue
}

// Handler responds to one PointerEvent dispatched for the Box it was
// registered against. A returned error is logged (see Dispatch) and does
// not stop other handlers from running.
type Handler func(target *Box, event PointerEvent) error

type eventKey struct {
	box  *Box
	kind EventKind
}

// EventQueue tracks pointer state against a Box tree (the current hover
// set, the currently-pressed path) and dispatches PointerEvents to
// registered Handlers. HandlePointer* methods enqueue events rather than
// firing handlers inline; Dispatch drains the queue, so a handler pushing
// further events via PushEvent is processed within the same Dispatch call
// instead of recursing.
type EventQueue struct {
	root     *Box
	handlers map[eventKey][]Handler
	// hovered mirrors hoveredPath as a set, for O(1) "is b still hovered"
	// membership checks; hoveredPath is the same boxes in the root-to-leaf
	// order HitTest produced them, kept only so HandlePointerMotion can
	// iterate them deterministically when computing HoverLeave - ranging
	// over hovered directly would work too, but Go's map iteration order is
	// intentionally randomized, which once made HoverLeave fire in a
	// different order every run.
	hovered     map[*Box]bool
	hoveredPath []*Box
	pressedPath []*Box
	focused     *Box
	pending     []PointerEvent
}

// NewEventQueue creates an EventQueue that hit-tests against root.
func NewEventQueue(root *Box) *EventQueue {
	return &EventQueue{
		root:     root,
		handlers: make(map[eventKey][]Handler),
		hovered:  make(map[*Box]bool),
	}
}

// Register subscribes handler to kind events on box. Multiple handlers may
// be registered for the same (box, kind) pair; all run, in registration
// order.
func (q *EventQueue) Register(box *Box, kind EventKind, handler Handler) {
	key := eventKey{box, kind}
	q.handlers[key] = append(q.handlers[key], handler)
}

// PushEvent enqueues a synthetic event for target, drained on the next
// Dispatch call (or later within the same call, if pushed from a handler).
func (q *EventQueue) PushEvent(kind EventKind, target *Box) {
	q.pending = append(q.pending, PointerEvent{Kind: kind, Target: target, Queue: q})
}

// HandlePointerMotion re-hit-tests root at pt and enqueues HoverEnter/
// HoverLeave for every box whose membership in the hit path changed since
// the last call - every box along the path counts as hovered (CSS
// :hover-like bubbling: hovering a button also hovers its containing
// panel), not just the topmost one. Both HoverEnter and HoverLeave fire in
// root-to-leaf order (HoverEnter because path already is; HoverLeave
// because it iterates hoveredPath, not the hovered map - see that field's
// doc comment) so the order is deterministic run to run.
func (q *EventQueue) HandlePointerMotion(pt Vec2i) {
	path := q.root.HitTest(pt)
	next := make(map[*Box]bool, len(path))
	for _, b := range path {
		next[b] = true
		if !q.hovered[b] {
			q.pending = append(q.pending, PointerEvent{Kind: EventHoverEnter, Target: b, Point: pt, Path: path, Queue: q})
		}
	}
	for _, b := range q.hoveredPath {
		if !next[b] {
			q.pending = append(q.pending, PointerEvent{Kind: EventHoverLeave, Target: b, Point: pt, Path: path, Queue: q})
		}
	}
	q.hovered = next
	q.hoveredPath = path
}

// pathContains reports whether box appears anywhere in path.
func pathContains(path []*Box, box *Box) bool {
	for _, b := range path {
		if b == box {
			return true
		}
	}
	return false
}

// Focus sets which single Box receives HandleTextInput/HandleKeyDown
// events, firing EventBlur on the previously-focused box (if any) and
// EventFocus on box (if non-nil). Pass nil to blur without focusing
// anything new. A no-op if box is already focused.
func (q *EventQueue) Focus(box *Box) {
	if q.focused == box {
		return
	}
	if q.focused != nil {
		q.pending = append(q.pending, PointerEvent{Kind: EventBlur, Target: q.focused, Queue: q})
	}
	q.focused = box
	if box != nil {
		q.pending = append(q.pending, PointerEvent{Kind: EventFocus, Target: box, Queue: q})
	}
}

// HandlePointerDown re-hit-tests root at pt and, if it hit anything, arms
// the whole hit path as pressed and enqueues PressDown for every box on it
// - same whole-path bubbling as HandlePointerMotion, not just the topmost
// box: a composite component (e.g. IconButton) registers press/click
// against its own outer box, which sits partway up the path from whichever
// leaf (icon or label) the pointer actually lands on, not at the very end
// of it.
//
// Also blurs whatever's currently focused if this click's path doesn't
// include it - checked before the empty-path early return below, not
// after, so a click that misses everything (path is empty) still blurs.
// Kept inline here rather than a separate opt-in method (unlike
// HandleContextMenu): focus-clearing is inherently a cross-cutting
// pointer-down concern every focusable component needs for free, not a
// per-component opt-in - factoring it out would just make each one
// re-implement the same outside-click-blur logic Overlay.CloseOnOutsideClick
// already shows is easy to get subtly wrong. Safe/dead-code for every
// existing demo: focused only ever becomes non-nil once something calls
// Focus, which today only TextInput does.
func (q *EventQueue) HandlePointerDown(pt Vec2i) {
	path := q.root.HitTest(pt)
	if q.focused != nil && !pathContains(path, q.focused) {
		q.Focus(nil)
	}
	if len(path) == 0 {
		return
	}
	q.pressedPath = path
	for _, b := range path {
		q.pending = append(q.pending, PointerEvent{Kind: EventPressDown, Target: b, Point: pt, Path: path, Queue: q})
	}
}

// HandlePointerUp enqueues PressUp for every box HandlePointerDown last
// armed, plus Click for whichever of those boxes are still under the
// pointer at release.
func (q *EventQueue) HandlePointerUp(pt Vec2i) {
	if q.pressedPath == nil {
		return
	}
	pressedPath := q.pressedPath
	q.pressedPath = nil

	path := q.root.HitTest(pt)
	stillHit := make(map[*Box]bool, len(path))
	for _, b := range path {
		stillHit[b] = true
	}

	for _, b := range pressedPath {
		q.pending = append(q.pending, PointerEvent{Kind: EventPressUp, Target: b, Point: pt, Path: path, Queue: q})
		if stillHit[b] {
			q.pending = append(q.pending, PointerEvent{Kind: EventClick, Target: b, Point: pt, Path: path, Queue: q})
		}
	}
}

// HandleContextMenu re-hit-tests root at pt and enqueues EventContextMenu
// for every box on the path - same whole-path bubbling as
// HandlePointerDown, but push-only and fully independent of pressedPath (a
// right-button press/release never needs to match up against a
// left-button drag the way HandlePointerDown/Up's own state does). Apps
// that don't care about context menus never call this; apps that do call
// it *in addition to* HandlePointerDown for the same point, only when the
// triggering button is the one they want to open a menu (typically
// BUTTON_RIGHT) - see components.ContextMenu.
func (q *EventQueue) HandleContextMenu(pt Vec2i) {
	path := q.root.HitTest(pt)
	for _, b := range path {
		q.pending = append(q.pending, PointerEvent{Kind: EventContextMenu, Target: b, Point: pt, Path: path, Queue: q})
	}
}

// HandleTextInput enqueues EventTextInput, carrying the typed/composed
// text fragment, for whichever box is currently focused (see Focus) - a
// no-op if nothing is. Unlike the pointer Handle* methods, this targets
// only the focused box directly, not a hit-test path: focus is exclusive
// to one box, there's no "path" for keyboard input to bubble along.
func (q *EventQueue) HandleTextInput(text string) {
	if q.focused == nil {
		return
	}
	q.pending = append(q.pending, PointerEvent{Kind: EventTextInput, Target: q.focused, Text: text, Queue: q})
}

// HandleKeyDown enqueues EventKeyDown, carrying which key was pressed, for
// whichever box is currently focused - a no-op if nothing is. Same
// focused-only targeting as HandleTextInput.
func (q *EventQueue) HandleKeyDown(key Key) {
	if q.focused == nil {
		return
	}
	q.pending = append(q.pending, PointerEvent{Kind: EventKeyDown, Target: q.focused, Key: key, Queue: q})
}

// Dispatch drains every pending event - including ones handlers push via
// PushEvent while this runs - invoking every Handler registered for each
// event's (Target, Kind) pair. Call once per frame after feeding the
// frame's pointer input through HandlePointer*.
func (q *EventQueue) Dispatch() {
	for len(q.pending) > 0 {
		event := q.pending[0]
		q.pending = q.pending[1:]
		for _, handler := range q.handlers[eventKey{event.Target, event.Kind}] {
			if err := handler(event.Target, event); err != nil {
				fmt.Println("event handler failed for", event.Target.Name, err)
			}
		}
	}
}
