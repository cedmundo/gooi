package layout

import (
	"fmt"
	"sort"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

/* Notes:
- Term "cross" refers to items that are perpendicular to direction
- Term "line" refers to items that are parallel to direction
*/

// FlowDirection either vertical or horizontal
type FlowDirection string

// Alignment of the child content
type Alignment string

// ResizeMode directive to change the behaviour of a box
type ResizeMode string

// OverflowMode how to handle overflowing of an item
type OverflowMode string

// PositionMode whether a box participates in its parent's flow layout
type PositionMode string

// Color is a standard RGBA8 color
type Color struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// Vec2i is a standard 2D vector of integers
type Vec2i struct {
	X int
	Y int
}

// Rect4i is a standard 2D box of intergers
type Rect4i struct {
	Top    int
	Bottom int
	Left   int
	Right  int
}

// Box is a tree element which can be transformed and rendered, they look like boxes on screen.
type Box struct {
	Name         string
	Color        Color
	Flow         FlowDirection
	Gap          int
	Position     Vec2i
	Size         Vec2i
	MinSize      Vec2i
	MaxSize      Vec2i
	ContentSize  Vec2i
	ScrollOffset Vec2i
	Padding      Rect4i
	LineAlign    Alignment
	// Margin is per-child space *outside* this box - the opposite of Padding
	// (inside, between the box edge and its children). It adds to the
	// footprint this box occupies from its parent's flow layout (siblings and
	// the parent's own content size see Size+Margin, not just Size), and
	// offsets this box's final Position inward from wherever it would
	// otherwise sit. Only meaningful for a PositionFlow child - an absolute
	// child already has Offset for exactly this purpose, so Margin is not
	// applied there.
	Margin      Rect4i
	CrossAlign  Alignment
	LineResize  ResizeMode
	CrossResize ResizeMode

	// AlignSelf overrides the parent's CrossAlign for this child alone, same as
	// CSS's align-self overriding align-items - "" (the zero value) means no
	// override, not AlignStart, even though AlignStart happens to also be
	// axisAlignOffset's default case. There's no line-axis equivalent (CSS
	// flexbox doesn't have one either - a single item's position along the
	// main axis isn't independently controllable, only its size via
	// Grow/Shrink/Percent).
	AlignSelf Alignment

	// Grow/Shrink only matter when LineResize is ResizeStretch: they weight how
	// this child's share of its parent's stretch/shrink space compares to its
	// siblings' (a sibling with Grow: 2 gets twice this one's share). Zero
	// (the Go default) means weight 1, same as CSS's flex-grow/flex-shrink
	// defaulting to an equal share - so leaving them unset reproduces the old
	// always-equal-split behavior exactly. There's no way to opt a child out
	// of shrinking entirely in this version; set MinSize as a floor instead.
	Grow   float32
	Shrink float32

	// LinePercent/CrossPercent only matter when LineResize/CrossResize is
	// ResizePercent: the child's size on that axis becomes this fraction
	// (0.0-1.0, e.g. 0.5 for 50%) of its parent's own content size on that
	// axis, clamped by MinSize/MaxSize same as every other resize mode. A
	// percent-sized child counts as fixed space for its siblings' stretch/
	// shrink accounting - it doesn't grow, shrink, or wrap-flex itself.
	LinePercent  float32
	CrossPercent float32

	// Columns, if > 0, makes this box a table: its Children (via the same
	// flowChildren filter as every other layout mode, so a PositionAbsolute
	// overlay still works untouched) are grouped row-major into rows of
	// Columns cells each - the last row may be partial. Flow, LineAlign,
	// CrossAlign, and a cell's own LineResize/CrossResize/Grow/Shrink/
	// LinePercent/CrossPercent/AlignSelf are all ignored - a table has its
	// own two-axis sizing model instead of this engine's normal single-axis
	// flex one (CSS table auto-layout, not CSS Grid's fr-unit track
	// algorithm): each column's width and each row's height auto-size to
	// the widest/tallest cell (own Size plus Margin) in that column/row,
	// and a cell's own Size is then forced to exactly its column's width
	// and row's height, so its background fills the whole cell like an
	// HTML <td> - a cell that wants smaller, aligned content just nests an
	// ordinary child box inside itself instead. Margin is still respected
	// on a cell; ZIndex already works for free, since paint order doesn't
	// care how a box's children were laid out.
	//
	// The table box itself still has a normal LineResize/CrossResize as far
	// as its own parent is concerned (that's a different thing from a
	// cell's, which is ignored) - if that stretches the table past its
	// natural column/row-track sum, distributeTableStretch grows the tracks
	// to fill the leftover space, in proportion to each track's own natural
	// size (matching a plain HTML <table>, not CSS Grid's fr-unit weights -
	// there's no way to give one column/row extra share beyond that ratio).
	// Tracks never shrink below their natural size, only grow.
	//
	// Track sizing is single-pass, driven by each cell's natural
	// (pre-table) size measured bottom-up before column widths exist -
	// fine for label/number/icon-style cells, but a cell that needs its
	// final width to size itself (a directly word-wrapped text cell, or a
	// nested Overflow: OverflowWrap box) won't wrap correctly against its
	// table-assigned column width. Overflow: OverflowScroll works normally
	// on a table; Overflow: OverflowWrap combined with Columns isn't
	// supported (it would fight the table's own sizing). No column/row
	// spanning or explicit (row,col) placement.
	Columns int

	Overflow     OverflowMode
	PositionMode PositionMode
	AnchorX      Alignment
	AnchorY      Alignment
	Offset       Vec2i

	// ZIndex controls paint order among siblings, independent of Children's
	// array order and unrelated to layout: Render stable-sorts a copy of
	// each box's Children by ZIndex (default 0) before painting them, so a
	// higher-ZIndex sibling is drawn on top of a lower one regardless of
	// where it sits in the slice. Ties keep their original relative order -
	// this project's only ordering mechanism before this field existed.
	// Purely a paint-order concept, same as CSS: it never affects layout -
	// measure/stretch/wrap/position all still walk Children in its real,
	// undisturbed order.
	ZIndex int

	Children []*Box

	// GPUTexture, if set, makes this box render a plain image, scaled to fill its
	// content box (Size minus Padding). It's a reference, not owned by the box -
	// the caller that loaded it (see LoadGPUImage in gpu.go) is responsible for
	// releasing it. GPUTextureSize is tracked separately because a *sdl.GPUTexture
	// is an opaque handle with no queryable dimensions, unlike sdl.Texture.
	GPUTexture     *sdl.GPUTexture
	GPUTextureSize Vec2i

	// Text, if set, makes this box a text leaf: it should have no Children (mixing
	// text and child boxes in one box isn't supported). Font must be set too - it's
	// a shared resource (opened once per file+size, not owned per box) so the
	// caller is responsible for its lifetime. TextColor is the glyph color, separate
	// from Color which is this box's own background fill. Overflow == OverflowWrap
	// word-wraps the text to this box's width instead of a single line, reusing the
	// same field that controls child-box wrapping.
	Text      string
	Font      *ttf.Font
	TextColor Color

	// ttfText is this box's SDL_ttf GPU text object, created lazily during
	// layout (see ensureTTFText, called from measureFixedSizesPass) - unlike
	// GPUTexture, it's owned by the box: SDL_ttf creates it for us, so Destroy
	// releases it. Both layout sizing (updateTextSize) and drawing (gpu.go's
	// prepareTextDraws) read from this same object, rather than the standalone
	// Font.StringSize/StringSizeWrapped functions - see ensureTTFText's doc.
	// textSeqs is transient, rebuilt every frame - the GPU vertex/index
	// buffers currently uploaded for this box's glyphs (see gpu.go's
	// textDrawSequence).
	ttfText  *ttf.Text
	textSeqs []textDrawSequence

	// set by the parent's stretchPass in absolute X/Y terms whenever it stretches
	// this box on that axis (LineResize/CrossResize are ambiguous on their own -
	// which axis they mean depends on the *parent's* Flow, which a box can't see
	// from its own Flow field). Read by wrap/text auto-grow to tell "my parent
	// already claimed this axis" apart from "this axis is free to grow".
	stretchedX bool
	stretchedY bool
}

const (
	FlowVertical   FlowDirection = "vertical"
	FlowHorizontal               = "horizontal"
)

const (
	AlignStart  Alignment = "start"
	AlignCenter           = "center"
	AlignEnd              = "end"

	// AlignBaseline is meaningful only for CrossAlign/AlignSelf (CSS
	// align-items/align-self has it; justify-content/LineAlign doesn't) - it
	// aligns each participating child's own text baseline instead of its box
	// edges or center. Only really well-defined when the cross axis is
	// vertical (a normal horizontal-flow row of text) - see baselineOffset's
	// doc for what it degrades to otherwise. Used for LineAlign,
	// axisAlignOffset/justifyOffsets don't recognize it and fall through to
	// their Start-like default, same graceful degradation the space-* values
	// below get when used for CrossAlign.
	AlignBaseline = "baseline"

	// The three below are meaningful only for LineAlign (CSS justify-content
	// has them; align-items/align-self and CrossAlign/AlignSelf don't) - they
	// distribute the line's free space *between* children instead of
	// positioning the whole block. Used anywhere else, axisAlignOffset
	// doesn't recognize them and falls through to its Start-like default, the
	// same graceful degradation any unrecognized Alignment value already gets.
	AlignSpaceBetween = "space-between"
	AlignSpaceAround  = "space-around"
	AlignSpaceEvenly  = "space-evenly"
)

const (
	ResizeFitContent ResizeMode = "fit"
	ResizeStretch               = "stretch"
	ResizeFixed                 = "fixed"
	ResizePercent               = "percent"
)

const (
	OverflowClip   OverflowMode = "clip"
	OverflowWrap                = "wrap"
	OverflowScroll              = "scroll"
)

const (
	// PositionFlow (default) participates in the parent's flow: it consumes line-axis
	// space, affects siblings and the parent's content size.
	PositionFlow PositionMode = "flow"
	// PositionAbsolute is positioned relative to the parent's padding box, ignoring
	// flow entirely: it doesn't consume space or affect siblings/content size. AnchorX
	// and AnchorY pick which edge (or center) Offset is measured from - AlignStart
	// (default) is the near edge (CSS left/top), AlignEnd is the far edge (CSS
	// right/bottom), AlignCenter is the center.
	PositionAbsolute = "absolute"
)

const ScrollSpeed = 20

func (c *Color) String() string {
	return fmt.Sprintf("(%d, %d, %d, %d)", c.R, c.G, c.B, c.A)
}

func (v *Vec2i) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

func (b *Box) String() string {
	return fmt.Sprintf("box[%s color=%s pos=%s size=%s min_size=%s max_size=%s content_size=%s scroll_offset=%s]\n",
		b.Name, b.Color.String(), b.Position.String(), b.Size.String(), b.MinSize.String(), b.MaxSize.String(),
		b.ContentSize.String(), b.ScrollOffset.String())
}

func (b *Box) Debug(depth int) {
	for range depth {
		fmt.Printf("  ")
	}

	fmt.Print(b.String())
	for _, child := range b.Children {
		child.Debug(depth + 1)
	}
}

// flowChildren returns the children that participate in flow layout, excluding
// those with PositionMode == PositionAbsolute.
func (b *Box) flowChildren() []*Box {
	flow := make([]*Box, 0, len(b.Children))
	for _, child := range b.Children {
		if child.PositionMode != PositionAbsolute {
			flow = append(flow, child)
		}
	}
	return flow
}

func (b *Box) measureFixedSizesPass(textEngine *ttf.TextEngine) {
	var measure Vec2i

	for _, child := range b.Children {
		child.measureFixedSizesPass(textEngine)
	}

	// curret box fixed size is equal to the children fixed sizes plus the
	// parent declared gap between children. Absolute children don't
	// participate: they don't consume flow space.
	flowChildren := b.flowChildren()
	if b.Columns > 0 {
		// a table's own size is entirely track-driven (see tableTracks) -
		// this replaces the normal single-axis sum below, and also assigns
		// each cell's final Size right here, since nothing else sizes a
		// table cell (stretchPass skips its own single-axis logic for a
		// table box entirely - see its own doc).
		colWidths, rowHeights := tableTracks(flowChildren, b.Columns)
		for i, cell := range flowChildren {
			col := i % b.Columns
			row := i / b.Columns
			cell.Size.X = colWidths[col] - marginSum(FlowHorizontal, cell.Margin)
			cell.Size.Y = rowHeights[row] - marginSum(FlowVertical, cell.Margin)
		}
		for _, w := range colWidths {
			measure.X += w
		}
		if len(colWidths) > 1 {
			measure.X += (len(colWidths) - 1) * b.Gap
		}
		for _, h := range rowHeights {
			measure.Y += h
		}
		if len(rowHeights) > 1 {
			measure.Y += (len(rowHeights) - 1) * b.Gap
		}
	} else {
		for _, child := range flowChildren {
			if b.Flow == FlowHorizontal {
				measure.X += child.Size.X + child.Margin.Left + child.Margin.Right + b.Gap
				crossExtent := child.Size.Y + child.Margin.Top + child.Margin.Bottom
				if crossExtent > measure.Y {
					measure.Y = crossExtent
				}
			} else {
				measure.Y += child.Size.Y + child.Margin.Top + child.Margin.Bottom + b.Gap
				crossExtent := child.Size.X + child.Margin.Left + child.Margin.Right
				if crossExtent > measure.X {
					measure.X = crossExtent
				}
			}
		}
	}

	// a text leaf's natural size comes from its unwrapped (single-line) glyph
	// metrics instead of children - this is only an estimate for boxes that will
	// end up word-wrapped: wrapPass corrects it once the box's final width (and
	// therefore its wrap width) is known.
	if b.Text != "" && b.Font != nil {
		b.ensureTTFText(textEngine)
		if b.ttfText != nil {
			if err := b.ttfText.SetWrapWidth(0); err != nil {
				fmt.Println("failed to reset wrap width for", b.Name, err)
			}
			w, h, err := b.ttfText.Size()
			if err == nil {
				measure.X = max(measure.X, int(w))
				measure.Y = max(measure.Y, int(h))
			}
		}
	} else if b.GPUTexture != nil {
		// unlike text, an image's size is already known the moment its GPUTexture is
		// set - no need to wait for a later pass to measure it.
		measure.X = max(measure.X, b.GPUTextureSize.X)
		measure.Y = max(measure.Y, b.GPUTextureSize.Y)
	}

	// add parent paddings
	measure.X += b.Padding.Left + b.Padding.Right
	measure.Y += b.Padding.Top + b.Padding.Bottom

	// remove latest gap (fence post problem) - not needed for a table, whose
	// measure.X/Y above are already an exact track-count-aware sum.
	if b.Columns == 0 && len(flowChildren) > 0 {
		if b.Flow == FlowHorizontal {
			measure.X -= b.Gap
		} else {
			measure.Y -= b.Gap
		}
	}

	// constraint the min size to the declared one
	b.ContentSize.X = max(b.MinSize.X, measure.X)
	b.ContentSize.Y = max(b.MinSize.Y, measure.Y)
	b.Size = b.ContentSize

	// constraint the max size to the declared one
	b.Size.X = clampMax(b.Size.X, b.MaxSize.X)
	b.Size.Y = clampMax(b.Size.Y, b.MaxSize.Y)
}

// clampMax caps size to max, unless max is 0 (unset), meaning no cap.
func clampMax(size, max int) int {
	if max > 0 {
		return min(size, max)
	}
	return size
}

// axisPtr returns a pointer to whichever of v.X/v.Y is the axis flow runs
// along, so a single call site can read or write it without repeating the
// Flow branch. Used throughout stretchPass, which now touches a child's line
// size, cross size, and their MinSize/MaxSize counterparts on multiple axes
// across three separate passes (grow, shrink, percent).
func axisPtr(flow FlowDirection, v *Vec2i) *int {
	if flow == FlowHorizontal {
		return &v.X
	}
	return &v.Y
}

// crossFlow is the axis perpendicular to flow - Vertical's cross is
// Horizontal and vice versa.
func crossFlow(flow FlowDirection) FlowDirection {
	if flow == FlowHorizontal {
		return FlowVertical
	}
	return FlowHorizontal
}

// marginNear/marginFar/marginSum read a child's Margin projected onto
// whichever axis flow runs along - near being the side closer to the box's
// own start (Left for Horizontal, Top for Vertical), far the opposite side.
// Margin sits outside the box (unlike Padding, inside it), so these are added
// as extra space around a child rather than folded into its own Size.
func marginNear(flow FlowDirection, m Rect4i) int {
	if flow == FlowHorizontal {
		return m.Left
	}
	return m.Top
}

func marginFar(flow FlowDirection, m Rect4i) int {
	if flow == FlowHorizontal {
		return m.Right
	}
	return m.Bottom
}

func marginSum(flow FlowDirection, m Rect4i) int {
	return marginNear(flow, m) + marginFar(flow, m)
}

// padNear/padFar are marginNear/marginFar's counterpart for a box's own
// Padding rather than a child's Margin.
func padNear(flow FlowDirection, p Rect4i) int {
	if flow == FlowHorizontal {
		return p.Left
	}
	return p.Top
}

func padFar(flow FlowDirection, p Rect4i) int {
	if flow == FlowHorizontal {
		return p.Right
	}
	return p.Bottom
}

// baselineOffset is the distance, on the cross axis, from the near edge of
// child's margin box to its text baseline - what every AlignBaseline sibling
// aligns against. Only meaningful when crossAxis is vertical (b.Flow is
// Horizontal, a normal row of text): a text box's baseline sits
// Font.Ascent() pixels below the top of its own padding box. Anything else -
// a plain color/image box, or a text box on a horizontal cross axis where
// "ascent" doesn't apply - synthesizes a baseline at its own far edge
// instead, same as CSS does for a non-text element without one of its own,
// so it behaves like AlignEnd relative to its baseline-aligned siblings.
func baselineOffset(crossAxis FlowDirection, child *Box) int {
	near := marginNear(crossAxis, child.Margin)
	if crossAxis == FlowVertical && child.Text != "" && child.Font != nil {
		return near + child.Padding.Top + int(child.Font.Ascent())
	}
	return near + *axisPtr(crossAxis, &child.Size) + marginFar(crossAxis, child.Margin)
}

// maxBaselineOffset is the largest baselineOffset among children whose
// effective CrossAlign is AlignBaseline - the shared baseline every one of
// them is positioned against. ok is false when none of children use
// AlignBaseline, so callers can fall back to the ordinary axisAlignOffset
// path entirely (this project's shared-baseline calculation isn't spec-
// accurate for the case where the combined ascent+descent of participants
// would need more room than the line/box's own cross size already provides -
// a known simplification, same spirit as stretchPass's non-iterative shrink).
func maxBaselineOffset(crossAxis FlowDirection, parent *Box, children []*Box) (offset int, ok bool) {
	for _, child := range children {
		if effectiveCrossAlign(parent, child) != AlignBaseline {
			continue
		}
		off := baselineOffset(crossAxis, child)
		if !ok || off > offset {
			offset = off
			ok = true
		}
	}
	return offset, ok
}

// growWeight/shrinkWeight treat an unset (zero-value) Grow/Shrink as weight 1,
// so a child that never touches these fields keeps the old always-equal-split
// behavior - only an explicit nonzero value opts into a custom weight.
func growWeight(w float32) float32 {
	if w <= 0 {
		return 1
	}
	return w
}

func shrinkWeight(w float32) float32 {
	if w <= 0 {
		return 1
	}
	return w
}

// resolvedPercentSize is `pct` of `available`, clamped to [minSize, maxSize]
// (maxSize 0 meaning unset, same convention as clampMax).
func resolvedPercentSize(pct float32, available, minSize, maxSize int) int {
	return clampMax(max(int(float32(available)*pct), minSize), maxSize)
}

func (b *Box) stretchPass() {
	if b.Columns > 0 {
		// a table cell's natural size was assigned in measureFixedSizesPass,
		// from its column/row track - but b.Size itself may have just been
		// grown by *this* call's caller (the table's own parent, via the
		// table's LineResize/CrossResize, same as any other child) beyond
		// that natural track sum. distributeTableStretch grows cells to fill
		// that leftover space; there's still no single-axis grow/shrink/
		// percent/cross-stretch to do for a table otherwise, so just recurse
		// into each child's own subtree after, same as the unconditional
		// recursion below for every other box.
		b.distributeTableStretch()
		for _, child := range b.Children {
			child.stretchPass()
		}
		return
	}

	flowChildren := b.flowChildren()

	lineFlow := b.Flow
	crossAxis := crossFlow(b.Flow)

	// content size (b's own size, minus padding) on each axis - what percent
	// sizing is relative to, and the starting point for remainingSpace before
	// any child is subtracted.
	contentSize := Vec2i{
		X: b.Size.X - (b.Padding.Left + b.Padding.Right),
		Y: b.Size.Y - (b.Padding.Top + b.Padding.Bottom),
	}
	lineContentSize := *axisPtr(lineFlow, &contentSize)
	crossContentSize := *axisPtr(crossAxis, &contentSize)

	remainingSpace := lineContentSize

	// stretchedX/Y are recorded in absolute axis terms because this is the
	// only place that actually knows how LineResize/CrossResize map to X/Y
	// for this child (it depends on b.Flow, which the child itself can't
	// see). Reset before any of the three line-axis passes below, all of
	// which can mark a child stretched on this axis.
	for _, child := range flowChildren {
		child.stretchedX = false
		child.stretchedY = false
	}
	markLineStretched := func(child *Box) {
		if lineFlow == FlowHorizontal {
			child.stretchedX = true
		} else {
			child.stretchedY = true
		}
	}

	// Pass 1: resolve every percent-sized child's line size immediately (it
	// behaves like a fixed size from here on - it doesn't grow or shrink),
	// tally grow weight for stretch children, and subtract every non-stretch
	// child's space from remainingSpace. Absolute children are skipped
	// entirely: they don't consume flow space.
	var totalGrowWeight float32
	for _, child := range flowChildren {
		switch child.LineResize {
		case ResizeStretch:
			totalGrowWeight += growWeight(child.Grow)
			remainingSpace -= b.Gap + marginSum(lineFlow, child.Margin)
		case ResizePercent:
			size := resolvedPercentSize(child.LinePercent, lineContentSize, *axisPtr(lineFlow, &child.MinSize), *axisPtr(lineFlow, &child.MaxSize))
			*axisPtr(lineFlow, &child.Size) = size
			markLineStretched(child)
			remainingSpace -= size + b.Gap + marginSum(lineFlow, child.Margin)
		default:
			remainingSpace -= *axisPtr(lineFlow, &child.Size) + b.Gap + marginSum(lineFlow, child.Margin)
		}
	}

	// remove last gap (fence post problem)
	if len(flowChildren) > 0 {
		remainingSpace += b.Gap
	}

	// Pass 2: grow - distribute remainingSpace (which can be negative, same
	// as before this weighted version: a stretch child still floors to its
	// own MinSize when there isn't enough room) across stretch children by
	// weight. Equal Grow (the default, weight 1) reproduces the old
	// even-split behavior exactly.
	if totalGrowWeight > 0 {
		for _, child := range flowChildren {
			if child.LineResize != ResizeStretch {
				continue
			}
			share := int(float32(remainingSpace) * growWeight(child.Grow) / totalGrowWeight)
			size := clampMax(max(share, *axisPtr(lineFlow, &child.MinSize)), *axisPtr(lineFlow, &child.MaxSize))
			*axisPtr(lineFlow, &child.Size) = size
			markLineStretched(child)
		}
	}

	// Pass 3: shrink - only reached when non-stretch/non-percent content
	// alone already exceeds the line axis (remainingSpace went negative
	// before any grow was even considered). Weighted by shrink-factor ×
	// current size (same idea as CSS flex-shrink: a bigger item absorbs more
	// of the reduction than a tiny one at the same weight) and floored at
	// MinSize. This is a single pass, not iterative: a child that hits its
	// MinSize floor before absorbing its full share doesn't hand the
	// remainder to the others, unlike a full CSS flex-shrink resolution.
	//
	// Skipped for OverflowWrap: at this point in MeasureLayout, wrapPass
	// hasn't run yet, so every child still looks like it needs to fit on one
	// line - which is exactly wrap's job to resolve by breaking onto more
	// lines, not stretchPass's job to resolve by shrinking everything down.
	// Shrinking here would fight wrap for the same overflow.
	if remainingSpace < 0 && b.Overflow != OverflowWrap {
		overflow := float32(-remainingSpace)
		type shrinkCandidate struct {
			child  *Box
			factor float32
		}
		var candidates []shrinkCandidate
		var totalShrinkFactor float32
		for _, child := range flowChildren {
			if child.LineResize == ResizeStretch || child.LineResize == ResizePercent {
				continue
			}
			factor := shrinkWeight(child.Shrink) * float32(*axisPtr(lineFlow, &child.Size))
			if factor <= 0 {
				continue
			}
			candidates = append(candidates, shrinkCandidate{child, factor})
			totalShrinkFactor += factor
		}
		if totalShrinkFactor > 0 {
			for _, c := range candidates {
				reduction := int(overflow * c.factor / totalShrinkFactor)
				p := axisPtr(lineFlow, &c.child.Size)
				*p = max(*p-reduction, *axisPtr(lineFlow, &c.child.MinSize))
				markLineStretched(c.child)
			}
		}
	}

	// Cross axis: stretch fills the parent's cross content size; percent is a
	// fraction of it. Both fully determine the child's cross size, so both
	// mark stretchedX/Y - same as this axis already meant "my parent decided
	// this, not me" for plain Stretch.
	for _, child := range flowChildren {
		switch child.CrossResize {
		case ResizeStretch:
			*axisPtr(crossAxis, &child.Size) = clampMax(crossContentSize-marginSum(crossAxis, child.Margin), *axisPtr(crossAxis, &child.MaxSize))
		case ResizePercent:
			*axisPtr(crossAxis, &child.Size) = resolvedPercentSize(child.CrossPercent, crossContentSize, *axisPtr(crossAxis, &child.MinSize), *axisPtr(crossAxis, &child.MaxSize))
		default:
			continue
		}
		if crossAxis == FlowHorizontal {
			child.stretchedX = true
		} else {
			child.stretchedY = true
		}
	}

	// recurse into every child regardless of PositionMode - their own subtree
	// still needs stretching.
	for _, child := range b.Children {
		child.stretchPass()
	}
}

// wrapLines groups children into lines that fit within availableLine space on the
// flow axis, starting a new line whenever the next child would overflow the current
// one. A child that alone exceeds availableLine still gets its own line.
func wrapLines(children []*Box, flow FlowDirection, availableLine, gap int) [][]*Box {
	var lines [][]*Box
	var current []*Box
	var used int

	for _, child := range children {
		lineSize := child.Size.X
		if flow != FlowHorizontal {
			lineSize = child.Size.Y
		}
		lineSize += marginSum(flow, child.Margin)

		needed := lineSize
		if len(current) > 0 {
			needed += gap
		}

		if len(current) > 0 && used+needed > availableLine {
			lines = append(lines, current)
			current = nil
			used = 0
			needed = lineSize
		}

		current = append(current, child)
		used += needed
	}

	if len(current) > 0 {
		lines = append(lines, current)
	}

	return lines
}

// lineLineSize is the total space a line's children take on the flow axis, gaps included.
func lineLineSize(line []*Box, flow FlowDirection, gap int) int {
	var size int
	for i, child := range line {
		lineSize := child.Size.X
		if flow != FlowHorizontal {
			lineSize = child.Size.Y
		}
		lineSize += marginSum(flow, child.Margin)
		if i > 0 {
			size += gap
		}
		size += lineSize
	}
	return size
}

// lineCrossSize is the largest cross-axis size (own size plus margin) among a
// line's children.
func lineCrossSize(line []*Box, flow FlowDirection) int {
	crossAxis := crossFlow(flow)
	var size int
	for _, child := range line {
		crossSize := child.Size.Y
		if flow != FlowHorizontal {
			crossSize = child.Size.X
		}
		crossSize += marginSum(crossAxis, child.Margin)
		size = max(size, crossSize)
	}
	return size
}

// tableTracks computes each column's width and each row's height for a
// table box (Columns > 0) - column N's width is the largest Size.X (plus
// left/right Margin) among every cell whose index % columns == N, row-major;
// row height is the same idea over index / columns. Called from both
// measureFixedSizesPass (to size the table itself and assign each cell's
// final Size) and measureTablePositionsPass (to lay cells out) - cheap
// enough to recompute rather than cache, same established pattern wrapLines
// already uses across wrapPass and measureWrapPositionsPass.
func tableTracks(cells []*Box, columns int) (colWidths, rowHeights []int) {
	rows := (len(cells) + columns - 1) / columns
	colWidths = make([]int, columns)
	rowHeights = make([]int, rows)
	for i, cell := range cells {
		col := i % columns
		row := i / columns
		colWidths[col] = max(colWidths[col], cell.Size.X+marginSum(FlowHorizontal, cell.Margin))
		rowHeights[row] = max(rowHeights[row], cell.Size.Y+marginSum(FlowVertical, cell.Margin))
	}
	return colWidths, rowHeights
}

// distributeTableStretch grows a table's cells to fill any extra space its
// own Size picked up from its parent's stretch (LineResize/CrossResize on
// the table box itself, same as any other child) beyond the natural
// column/row-track sum tableTracks would otherwise produce - without this, a
// table stretched wider/taller than its content would just leave dead space
// past the last column/row. Extra space on each axis is split across that
// axis's tracks in proportion to their natural size (a wider column absorbs
// more of the extra than a narrow one), matching a plain HTML <table>'s
// default auto-layout, not CSS Grid's fr-unit system - there's no way to
// give one column/row a bigger share than its natural size already implies.
// Only grows tracks (extra <= 0, i.e. the table ended up smaller than its
// natural content, is left alone - same as this engine's tables not
// supporting shrink at all, see the Columns field doc).
func (b *Box) distributeTableStretch() {
	cells := b.flowChildren()
	if len(cells) == 0 {
		return
	}

	colWidths, rowHeights := tableTracks(cells, b.Columns)

	// colSum/rowSum (gap-free) is the ratio *denominator* below - it has to
	// match what the numerator (a single track's own width/height) is a
	// fraction of. naturalX/Y (gap-inclusive) is a different number, only
	// used to figure out how much extra space there even is; using it as the
	// ratio denominator too was an earlier bug here - since gaps are a fixed
	// cost unrelated to any one column/row's own size, colSum/rowSum
	// (summing to strictly less than naturalX/Y whenever there's more than
	// one track) was the right fraction of extraX/Y to have handed out, and
	// using naturalX/Y instead systematically under-distributed by however
	// much of the box's content size was gaps rather than track content.
	var colSum, rowSum int
	for _, w := range colWidths {
		colSum += w
	}
	for _, h := range rowHeights {
		rowSum += h
	}

	naturalX := colSum
	if len(colWidths) > 1 {
		naturalX += (len(colWidths) - 1) * b.Gap
	}
	naturalY := rowSum
	if len(rowHeights) > 1 {
		naturalY += (len(rowHeights) - 1) * b.Gap
	}

	extraX := b.Size.X - (b.Padding.Left + b.Padding.Right) - naturalX
	extraY := b.Size.Y - (b.Padding.Top + b.Padding.Bottom) - naturalY

	if extraX > 0 && colSum > 0 {
		for i, w := range colWidths {
			colWidths[i] = w + int(float32(extraX)*float32(w)/float32(colSum))
		}
	}
	if extraY > 0 && rowSum > 0 {
		for i, h := range rowHeights {
			rowHeights[i] = h + int(float32(extraY)*float32(h)/float32(rowSum))
		}
	}

	for i, cell := range cells {
		col := i % b.Columns
		row := i / b.Columns
		cell.Size.X = colWidths[col] - marginSum(FlowHorizontal, cell.Margin)
		cell.Size.Y = rowHeights[row] - marginSum(FlowVertical, cell.Margin)
	}
}

// textWrapWidth is the pixel width text should wrap to, 0 meaning
// single-line/unwrapped (per TTF's convention). Shared between layout sizing
// (updateTextSize, below) and visual wrapping (gpu.go's prepareTextDraws) so
// the two can never disagree about how wide a line of text is allowed to be.
func (b *Box) textWrapWidth() int {
	if b.Overflow != OverflowWrap {
		return 0
	}
	return max(1, b.Size.X-(b.Padding.Left+b.Padding.Right))
}

// ensureTTFText lazily creates this box's GPU text object and keeps its
// string in sync. Sizing (updateTextSize, below) and drawing (gpu.go's
// prepareTextDraws) both read from this same object via Size()/GPUDrawData()
// instead of the standalone Font.StringSize/StringSizeWrapped functions,
// which turned out to silently return (0,0) against this project's installed
// libSDL3_ttf.so after the go-sdl3 upgrade - rather than chase why, this
// keeps a single, already-working source of truth for text metrics.
func (b *Box) ensureTTFText(engine *ttf.TextEngine) {
	if b.Text == "" || b.Font == nil || engine == nil {
		return
	}
	if b.ttfText == nil {
		t, err := engine.CreateText(b.Font, b.Text)
		if err != nil {
			fmt.Println("failed to create gpu text for", b.Name, err)
			return
		}
		b.ttfText = t
	} else {
		b.ttfText.SetString(b.Text)
	}
}

// updateTextSize corrects ContentSize (and, for a wrapped non-stretched box,
// Size) from the real word-wrapped text metrics, once this box's final width
// is known - measureFixedSizesPass could only estimate with a single-line
// guess before wrapping was decided. This reapplies every call (not cached)
// since it's cheap: it only measures, it doesn't rasterize anything - drawing
// the glyphs themselves is a separate concern (see gpu.go's prepareTextDraws).
func (b *Box) updateTextSize() {
	wrapWidth := b.textWrapWidth()
	if wrapWidth == 0 {
		return
	}

	if b.ttfText == nil {
		return
	}
	if err := b.ttfText.SetWrapWidth(int32(wrapWidth)); err != nil {
		fmt.Println("failed to set wrap width for", b.Name, err)
		return
	}
	w, h, err := b.ttfText.Size()
	if err != nil {
		fmt.Println("failed to measure wrapped text for", b.Name, err)
		return
	}

	b.ContentSize.X = int(w) + b.Padding.Left + b.Padding.Right
	b.ContentSize.Y = int(h) + b.Padding.Top + b.Padding.Bottom
	// text always wraps into more rows growing downward, regardless of this
	// box's own (meaningless, for a leaf) Flow - so the axis to grow is
	// always Y, unless the parent already claimed it via stretch.
	if !b.stretchedY {
		b.Size.Y = clampMax(max(b.MinSize.Y, b.ContentSize.Y), b.MaxSize.Y)
	}
}

// CaretOffset returns the absolute screen position (same coordinate space
// as Position itself) where a text caret immediately before byteOffset
// into Text should be drawn, and whether it could be determined at all
// (false if there's no ttfText yet - Text=="" or MeasureLayout hasn't run
// since Text was last set). Uses ttfText.SubString (TTF_GetTextSubString),
// the same glyph-shaping-aware object already used for sizing above - see
// ttfText's own doc comment for why Font.StringSize isn't used instead.
func (b *Box) CaretOffset(byteOffset int) (Vec2i, bool) {
	if b.ttfText == nil {
		return Vec2i{}, false
	}
	sub, err := b.ttfText.SubString(int32(byteOffset))
	if err != nil {
		return Vec2i{}, false
	}
	return Vec2i{
		X: b.Position.X + b.Padding.Left + int(sub.Rect.X),
		Y: b.Position.Y + b.Padding.Top + int(sub.Rect.Y),
	}, true
}

func (b *Box) wrapPass() {
	// tranverse children first
	for _, child := range b.Children {
		child.wrapPass()
	}

	// wrapping changes the content size from "one line as long as needed" to
	// "as wide as the available line space, as tall as all the wrapped lines
	// stacked with gaps" - recompute it here now that every child's own Size
	// is final, so the overflow/scroll logic below sees the real footprint.
	flowChildren := b.flowChildren()
	if b.Overflow == OverflowWrap && len(flowChildren) > 0 {
		var availableLine int
		if b.Flow == FlowHorizontal {
			availableLine = b.Size.X - (b.Padding.Left + b.Padding.Right)
		} else {
			availableLine = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
		}

		lines := wrapLines(flowChildren, b.Flow, availableLine, b.Gap)

		var maxLine, totalCross int
		for i, line := range lines {
			maxLine = max(maxLine, lineLineSize(line, b.Flow, b.Gap))
			if i > 0 {
				totalCross += b.Gap
			}
			totalCross += lineCrossSize(line, b.Flow)
		}

		if b.Flow == FlowHorizontal {
			b.ContentSize.X = maxLine + b.Padding.Left + b.Padding.Right
			b.ContentSize.Y = totalCross + b.Padding.Top + b.Padding.Bottom
		} else {
			b.ContentSize.Y = maxLine + b.Padding.Top + b.Padding.Bottom
			b.ContentSize.X = totalCross + b.Padding.Left + b.Padding.Right
		}

		// measureFixedSizesPass sized this box before wrapping was decided, so a
		// FitContent box is still sized for one line. Now that we know the real
		// wrapped footprint, let it grow on the cross axis (relative to this
		// box's own Flow, since that's what decides which axis stacks the
		// wrapped lines) to fit - unless the parent already claimed that axis
		// via stretch.
		if b.Flow == FlowHorizontal {
			if !b.stretchedY {
				b.Size.Y = clampMax(max(b.MinSize.Y, b.ContentSize.Y), b.MaxSize.Y)
			}
		} else {
			if !b.stretchedX {
				b.Size.X = clampMax(max(b.MinSize.X, b.ContentSize.X), b.MaxSize.X)
			}
		}
	}

	if b.Text != "" && b.Font != nil {
		b.updateTextSize()
	}

	if b.ContentSize.X > b.Size.X {
		fmt.Printf("detected overflow on X for %s", b.String())
	}
	if b.ContentSize.Y > b.Size.Y {
		fmt.Printf("detected overflow on Y for %s", b.String())
	}

	// limit max scroll to the size of missing content only (overflown)
	maxScrollX := max(0, b.ContentSize.X-b.Size.X)
	maxScrollY := max(0, b.ContentSize.Y-b.Size.Y)

	// clamp the scroll offset (either input or previous state) to the max scroll or zero.
	b.ScrollOffset.X = min(max(b.ScrollOffset.X, 0), maxScrollX)
	b.ScrollOffset.Y = min(max(b.ScrollOffset.Y, 0), maxScrollY)
}

// axisAlignOffset computes the offset of the aligned content along one axis, given
// the box's size, its children's total size on that axis, and the near/far padding.
func axisAlignOffset(align Alignment, size, childrenSize, padNear, padFar int) int {
	switch align {
	case AlignEnd:
		return size - childrenSize - padFar
	case AlignCenter:
		// center within the content area, not the whole box, so unequal
		// near/far padding is respected (same result as size/2 -
		// childrenSize/2 when both paddings are equal)
		return padNear + (size-padNear-padFar)/2 - childrenSize/2
	default:
		return padNear
	}
}

// justifyOffsets is axisAlignOffset's line-axis counterpart, extended to
// cover justify-content's space-between/around/evenly: instead of a single
// offset positioning the whole n-children block (childrenSize, gaps
// included via the declared gap), these spread the line's leftover free
// space as *extra* spacing between children, on top of gap - so a declared
// Gap still acts as a spacing floor rather than being ignored, matching how
// CSS's gap property composes with justify-content today. Start/Center/End
// are unchanged from axisAlignOffset: a single offset, gap untouched between
// every pair.
func justifyOffsets(align Alignment, size, childrenSize, n, gap, padNear, padFar int) (start, betweenGap int) {
	free := max(0, size-childrenSize-padNear-padFar)
	switch align {
	case AlignSpaceBetween:
		if n <= 1 {
			return padNear, gap
		}
		return padNear, gap + free/(n-1)
	case AlignSpaceAround:
		slot := free / max(n, 1)
		return padNear + slot/2, gap + slot
	case AlignSpaceEvenly:
		g := free / (n + 1)
		return padNear + g, gap + g
	default:
		return axisAlignOffset(align, size, childrenSize, padNear, padFar), gap
	}
}

// effectiveCrossAlign is child's own AlignSelf if set, falling back to
// parent's CrossAlign otherwise. Can't just pass child.AlignSelf straight to
// axisAlignOffset: "" needs to mean "inherit whatever the parent chose", not
// "Start regardless of the parent's actual CrossAlign" (which is what
// axisAlignOffset's own default case would otherwise silently produce).
func effectiveCrossAlign(parent, child *Box) Alignment {
	if child.AlignSelf != "" {
		return child.AlignSelf
	}
	return parent.CrossAlign
}

// measureTablePositionsPass positions a table's cells (Columns > 0) at
// cumulative column-X/row-Y offsets built from tableTracks - the same tracks
// measureFixedSizesPass already used to size the table and every cell, so
// this call is idempotent (a cell's Size already equals its track size minus
// its own margin, same established pattern wrapLines already gets called
// fresh from multiple passes).
func (b *Box) measureTablePositionsPass() {
	cells := b.flowChildren()
	if len(cells) == 0 {
		return
	}

	colWidths, rowHeights := tableTracks(cells, b.Columns)

	colX := make([]int, len(colWidths))
	x := b.Padding.Left
	for i, w := range colWidths {
		colX[i] = x
		x += w + b.Gap
	}

	rowY := make([]int, len(rowHeights))
	y := b.Padding.Top
	for i, h := range rowHeights {
		rowY[i] = y
		y += h + b.Gap
	}

	for i, cell := range cells {
		col := i % b.Columns
		row := i / b.Columns
		cell.Position.X = b.Position.X + colX[col] + cell.Margin.Left - b.ScrollOffset.X
		cell.Position.Y = b.Position.Y + rowY[row] + cell.Margin.Top - b.ScrollOffset.Y
		cell.measurePositionsPass()
	}
}

// measureWrapPositionsPass positions children across multiple lines (rows for
// horizontal flow, columns for vertical flow) instead of a single one.
// LineAlign applies independently within each line. CrossAlign works at two
// levels, matching CSS flexbox's align-content vs align-items/align-self:
// it positions the stack of lines as a whole (crossOffset, below), and
// separately - per child, via effectiveCrossAlign - positions each child
// within its own line's cross extent (childCrossOffset, below).
func (b *Box) measureWrapPositionsPass() {
	flowChildren := b.flowChildren()
	if len(flowChildren) == 0 {
		return
	}

	var availableLine int
	if b.Flow == FlowHorizontal {
		availableLine = b.Size.X - (b.Padding.Left + b.Padding.Right)
	} else {
		availableLine = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
	}

	lines := wrapLines(flowChildren, b.Flow, availableLine, b.Gap)
	crossAxis := crossFlow(b.Flow)

	var totalCross int
	for i, line := range lines {
		if i > 0 {
			totalCross += b.Gap
		}
		totalCross += lineCrossSize(line, b.Flow)
	}

	var crossOffset int
	if b.Flow == FlowHorizontal {
		crossOffset = axisAlignOffset(b.CrossAlign, b.Size.Y, totalCross, b.Padding.Top, b.Padding.Bottom) - b.ScrollOffset.Y
	} else {
		crossOffset = axisAlignOffset(b.CrossAlign, b.Size.X, totalCross, b.Padding.Left, b.Padding.Right) - b.ScrollOffset.X
	}

	for _, line := range lines {
		lineSize := lineLineSize(line, b.Flow, b.Gap)
		lineCross := lineCrossSize(line, b.Flow)

		var lineOffset, betweenGap int
		if b.Flow == FlowHorizontal {
			lineOffset, betweenGap = justifyOffsets(b.LineAlign, b.Size.X, lineSize, len(line), b.Gap, b.Padding.Left, b.Padding.Right)
			lineOffset -= b.ScrollOffset.X
		} else {
			lineOffset, betweenGap = justifyOffsets(b.LineAlign, b.Size.Y, lineSize, len(line), b.Gap, b.Padding.Top, b.Padding.Bottom)
			lineOffset -= b.ScrollOffset.Y
		}

		// maxBaseline is computed per line, from only that line's
		// AlignBaseline participants - each wrapped line is its own
		// independent baseline-alignment context.
		lineMaxBaseline, lineHasBaseline := maxBaselineOffset(crossAxis, b, line)

		var siblingOffset int
		for _, child := range line {
			// child's own cross offset *within this line* - AlignStart (the
			// default) always resolves to 0 here regardless of lineCross/the
			// child's own cross size, so this is a no-op for every existing
			// wrap box, which all leave CrossAlign unset. Same margin-box
			// treatment as measurePositionsPass: the alignment subject is the
			// child's size plus its own margin, then marginNear nudges the
			// box forward from wherever that margin box landed.
			align := effectiveCrossAlign(b, child)
			var childCrossOffset int
			if align == AlignBaseline && lineHasBaseline {
				childCrossOffset = lineMaxBaseline - baselineOffset(crossAxis, child)
			} else {
				childCrossMarginBox := *axisPtr(crossAxis, &child.Size) + marginSum(crossAxis, child.Margin)
				childCrossOffset = axisAlignOffset(align, lineCross, childCrossMarginBox, 0, 0) + marginNear(crossAxis, child.Margin)
			}

			if b.Flow == FlowHorizontal {
				child.Position.X = b.Position.X + lineOffset + siblingOffset + child.Margin.Left
				child.Position.Y = b.Position.Y + crossOffset + childCrossOffset
				siblingOffset += child.Size.X + child.Margin.Left + child.Margin.Right + betweenGap
			} else {
				child.Position.Y = b.Position.Y + lineOffset + siblingOffset + child.Margin.Top
				child.Position.X = b.Position.X + crossOffset + childCrossOffset
				siblingOffset += child.Size.Y + child.Margin.Top + child.Margin.Bottom + betweenGap
			}

			child.measurePositionsPass()
		}

		crossOffset += lineCross + b.Gap
	}
}

// positionAbsoluteChild places an absolutely positioned child relative to this
// box's padding box, ignoring flow entirely: it doesn't consume space from
// siblings and isn't affected by this box's ScrollOffset. AnchorX/AnchorY pick
// which edge Offset is measured from, reusing the same axisAlignOffset used to
// align flow content - AlignStart/AlignCenter are the same as there, and
// AlignEnd additionally flips Offset's sign so a positive value moves inward
// from the far edge, matching CSS's right/bottom.
func (b *Box) positionAbsoluteChild(child *Box) {
	x := axisAlignOffset(child.AnchorX, b.Size.X, child.Size.X, b.Padding.Left, b.Padding.Right)
	y := axisAlignOffset(child.AnchorY, b.Size.Y, child.Size.Y, b.Padding.Top, b.Padding.Bottom)

	if child.AnchorX == AlignEnd {
		x -= child.Offset.X
	} else {
		x += child.Offset.X
	}
	if child.AnchorY == AlignEnd {
		y -= child.Offset.Y
	} else {
		y += child.Offset.Y
	}

	child.Position.X = b.Position.X + x
	child.Position.Y = b.Position.Y + y
	child.measurePositionsPass()
}

func (b *Box) measurePositionsPass() {
	for _, child := range b.Children {
		if child.PositionMode == PositionAbsolute {
			b.positionAbsoluteChild(child)
		}
	}

	if b.Columns > 0 {
		b.measureTablePositionsPass()
		return
	}

	if b.Overflow == OverflowWrap {
		b.measureWrapPositionsPass()
		return
	}

	var siblingOffset int
	var lineOffset int
	var lineChildrenSize int

	// sum of children's line-axis sizes - what LineAlign positions as a
	// contiguous run (CSS justify-content: there's no per-child override of
	// where it sits along the main axis, only of its size via
	// Grow/Shrink/Percent). Cross axis has no equivalent block measurement
	// any more: each child is now aligned independently within b's own full
	// cross size (see the per-child loop below), not as a shared block - that
	// also means a mismatched-cross-size sibling centers/end-aligns against
	// b's real height/width, not against the tallest/widest sibling.
	flowChildren := b.flowChildren()
	crossAxis := crossFlow(b.Flow)
	for _, child := range flowChildren {
		if b.Flow == FlowHorizontal {
			lineChildrenSize += child.Size.X + child.Margin.Left + child.Margin.Right + b.Gap
		} else {
			lineChildrenSize += child.Size.Y + child.Margin.Top + child.Margin.Bottom + b.Gap
		}
	}

	// remove latest gap (fence post problem)
	if len(flowChildren) > 0 {
		lineChildrenSize -= b.Gap
	}

	var betweenGap int
	if b.Flow == FlowHorizontal {
		lineOffset, betweenGap = justifyOffsets(b.LineAlign, b.Size.X, lineChildrenSize, len(flowChildren), b.Gap, b.Padding.Left, b.Padding.Right)
	} else {
		lineOffset, betweenGap = justifyOffsets(b.LineAlign, b.Size.Y, lineChildrenSize, len(flowChildren), b.Gap, b.Padding.Top, b.Padding.Bottom)
	}

	crossSize := *axisPtr(crossAxis, &b.Size)
	crossPadNear, crossPadFar := padNear(crossAxis, b.Padding), padFar(crossAxis, b.Padding)
	maxBaseline, hasBaseline := maxBaselineOffset(crossAxis, b, flowChildren)

	// Move each child to its position relative to its parent and its sibblings,
	for _, child := range flowChildren {
		// child's own cross offset, independent of its siblings - AlignStart
		// (the default) always resolves to padNear here regardless of b.Size/
		// the child's own cross size, so this is a no-op for every existing
		// box, which all leave CrossAlign/AlignSelf unset. The alignment
		// subject is the child's *margin box* (own size plus its near/far
		// margin), matching CSS align-items - marginNear then nudges the
		// child's own box forward from wherever that margin box landed.
		// AlignBaseline instead positions the child so its own baseline lands
		// at maxBaseline, computed above from every AlignBaseline sibling.
		align := effectiveCrossAlign(b, child)
		var crossOffset int
		if align == AlignBaseline && hasBaseline {
			crossOffset = crossPadNear + maxBaseline - baselineOffset(crossAxis, child)
		} else {
			childCrossMarginBox := *axisPtr(crossAxis, &child.Size) + marginSum(crossAxis, child.Margin)
			crossOffset = axisAlignOffset(align, crossSize, childCrossMarginBox, crossPadNear, crossPadFar) + marginNear(crossAxis, child.Margin)
		}

		if b.Flow == FlowHorizontal {
			child.Position.X = b.Position.X + lineOffset + siblingOffset + child.Margin.Left - b.ScrollOffset.X
			child.Position.Y = b.Position.Y + crossOffset - b.ScrollOffset.Y
			siblingOffset += child.Size.X + child.Margin.Left + child.Margin.Right + betweenGap
		} else {
			child.Position.Y = b.Position.Y + lineOffset + siblingOffset + child.Margin.Top - b.ScrollOffset.Y
			child.Position.X = b.Position.X + crossOffset - b.ScrollOffset.X
			siblingOffset += child.Size.Y + child.Margin.Top + child.Margin.Bottom + betweenGap
		}

		// Tranverse children, applying the position transformation downwards
		child.measurePositionsPass()
	}
}

// Destroy releases any GPU resources this box's subtree owns itself. Fonts
// aren't touched here: they're shared resources owned by whoever loaded them,
// not by the boxes that reference them - same for a plain image box's
// GPUTexture, which the box only references, not owns (see the GPUTexture
// field doc). A text box's ttfText is different: SDL_ttf creates it for us,
// so the box owns it and must release it. textSeqs isn't touched here - it's
// rebuilt and released every frame (see gpu.go's prepareTextDraws), not tied
// to the box's own lifetime.
func (b *Box) Destroy() {
	if b.ttfText != nil {
		b.ttfText.Destroy()
		b.ttfText = nil
	}
	for _, child := range b.Children {
		child.Destroy()
	}
}

// Contains returns true if current box contains a point
func (b *Box) Contains(pt Vec2i) bool {
	return pt.X >= b.Position.X && pt.X < b.Position.X+b.Size.X &&
		pt.Y >= b.Position.Y && pt.Y < b.Position.Y+b.Size.Y
}

// paintOrder returns children sorted by ZIndex (stable, so ties keep their
// original declaration order) - the order Render paints them in, front
// (topmost) last. Shared with HitTest so hit-testing always agrees with what
// was actually drawn on top.
func paintOrder(children []*Box) []*Box {
	ordered := make([]*Box, len(children))
	copy(ordered, children)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].ZIndex < ordered[j].ZIndex
	})
	return ordered
}

// HitTest returns the root(b)-to-leaf chain of every box whose bounds
// contain pt, descending in paint order (same ZIndex/declaration-order
// priority as Render) so the last element is the topmost box actually under
// the point. Returns nil if pt falls outside b's own bounds.
//
// Only recursing into a child once its own Contains(pt) has already passed
// reproduces Render's per-level scissor clipping (each box clips its
// children to its own Position/Size before drawing them) without tracking a
// separate clip-rect stack: a path can never reach into a descendant whose
// bounds sit outside an ancestor's, exactly mirroring what's visible.
func (b *Box) HitTest(pt Vec2i) []*Box {
	if !b.Contains(pt) {
		return nil
	}
	ordered := paintOrder(b.Children)
	for i := len(ordered) - 1; i >= 0; i-- {
		if path := ordered[i].HitTest(pt); path != nil {
			return append([]*Box{b}, path...)
		}
	}
	return []*Box{b}
}

// FindScrollableAt returns the innermost, topmost scrollable box containing
// pt, or nil.
func (b *Box) FindScrollableAt(pt Vec2i) *Box {
	path := b.HitTest(pt)
	for i := len(path) - 1; i >= 0; i-- {
		// a wrap container can still overflow its cross axis (more lines than
		// fit), so it's scrollable too, same as a plain OverflowScroll box.
		if path[i].Overflow == OverflowScroll || path[i].Overflow == OverflowWrap {
			return path[i]
		}
	}
	return nil
}

func (b *Box) MeasureLayout(textEngine *ttf.TextEngine) {
	b.measureFixedSizesPass(textEngine)
	b.stretchPass()
	b.wrapPass()
	b.measurePositionsPass()
}
