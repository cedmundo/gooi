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
	EventCustom
)

// PointerEvent is what a Handler receives. Target is the Box the handler
// was registered against; Path is the full HitTest result at the moment
// this event was generated (nil for a PushEvent-originated event, which
// isn't tied to a hit-test) so a handler can inspect siblings/ancestors;
// Queue lets a handler push further events (see PushEvent).
type PointerEvent struct {
	Kind   EventKind
	Target *Box
	Point  Vec2i
	Path   []*Box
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
// set, the currently-pressed box) and dispatches PointerEvents to
// registered Handlers. HandlePointer* methods enqueue events rather than
// firing handlers inline; Dispatch drains the queue, so a handler pushing
// further events via PushEvent is processed within the same Dispatch call
// instead of recursing.
type EventQueue struct {
	root     *Box
	handlers map[eventKey][]Handler
	hovered  map[*Box]bool
	pressed  *Box
	pending  []PointerEvent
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
// panel), not just the topmost one.
func (q *EventQueue) HandlePointerMotion(pt Vec2i) {
	path := q.root.HitTest(pt)
	next := make(map[*Box]bool, len(path))
	for _, b := range path {
		next[b] = true
		if !q.hovered[b] {
			q.pending = append(q.pending, PointerEvent{Kind: EventHoverEnter, Target: b, Point: pt, Path: path, Queue: q})
		}
	}
	for b := range q.hovered {
		if !next[b] {
			q.pending = append(q.pending, PointerEvent{Kind: EventHoverLeave, Target: b, Point: pt, Path: path, Queue: q})
		}
	}
	q.hovered = next
}

// HandlePointerDown re-hit-tests root at pt and, if it hit anything, arms
// the topmost (frontmost) box as pressed and enqueues PressDown for it.
func (q *EventQueue) HandlePointerDown(pt Vec2i) {
	path := q.root.HitTest(pt)
	if len(path) == 0 {
		return
	}
	target := path[len(path)-1]
	q.pressed = target
	q.pending = append(q.pending, PointerEvent{Kind: EventPressDown, Target: target, Point: pt, Path: path, Queue: q})
}

// HandlePointerUp enqueues PressUp for whichever box HandlePointerDown last
// armed, plus Click if the pointer is still over that same box when
// released.
func (q *EventQueue) HandlePointerUp(pt Vec2i) {
	if q.pressed == nil {
		return
	}
	target := q.pressed
	q.pressed = nil
	path := q.root.HitTest(pt)
	q.pending = append(q.pending, PointerEvent{Kind: EventPressUp, Target: target, Point: pt, Path: path, Queue: q})
	if len(path) > 0 && path[len(path)-1] == target {
		q.pending = append(q.pending, PointerEvent{Kind: EventClick, Target: target, Point: pt, Path: path, Queue: q})
	}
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
