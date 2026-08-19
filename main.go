package main

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/bin/binimg"
	"github.com/Zyko0/go-sdl3/bin/binsdl"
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
	CrossAlign   Alignment
	LineResize   ResizeMode
	CrossResize  ResizeMode
	Overflow     OverflowMode
	PositionMode PositionMode
	AnchorX      Alignment
	AnchorY      Alignment
	Offset       Vec2i
	Children     []*Box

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
)

const (
	ResizeFitContent ResizeMode = "fit"
	ResizeStretch               = "stretch"
	ResizeFixed                 = "fixed"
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

const scrollSpeed = 20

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
	for _, child := range flowChildren {
		if b.Flow == FlowHorizontal {
			measure.X += child.Size.X + b.Gap
			if child.Size.Y > measure.Y {
				measure.Y = child.Size.Y
			}
		} else {
			measure.Y += child.Size.Y + b.Gap
			if child.Size.X > measure.X {
				measure.X = child.Size.X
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

	// remove latest gap (fence post problem)
	if len(flowChildren) > 0 {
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

func (b *Box) stretchPass() {
	var stretchedChildren int
	var remainingSpace int

	// init remainingSpace with the direction's (H/V) size minus the padding
	// from both sides (bot&top/left/right)
	if b.Flow == FlowHorizontal {
		remainingSpace = b.Size.X - (b.Padding.Left + b.Padding.Right)
	} else {
		remainingSpace = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
	}

	// iterate over children to:
	//	1 - If they are resizable in the same direction as current box:
	//		Count how many strechedChildren there are (to split the space evenly)
	//		Substract the gaps from the remainingSpace
	//	2 - If not, then substract their fixed sizes and the gaps.
	// Absolute children are skipped: they're not stretched and don't consume space.
	flowChildren := b.flowChildren()
	for _, child := range flowChildren {
		// how many children will need space
		if child.LineResize == ResizeStretch {
			stretchedChildren += 1
			remainingSpace -= b.Gap
		} else {
			// how much space (fixed) children are taking space
			if b.Flow == FlowHorizontal {
				remainingSpace -= child.Size.X + b.Gap
			} else {
				remainingSpace -= child.Size.Y + b.Gap
			}
		}
	}

	// remove last gap (fence post problem)
	if len(flowChildren) > 0 {
		remainingSpace += b.Gap
	}

	// get the total distributed space dividing the remaining space by stretched children
	var distributedSpace int
	if stretchedChildren > 0 {
		distributedSpace = remainingSpace / stretchedChildren
	}

	// 1.set the sizes of the stretched children to the distributed space on line
	// 2.set the sizes of the stretched children to parent size on cross
	// stretchedX/Y are recorded here, in absolute axis terms, because this is the
	// only place that actually knows how LineResize/CrossResize map to X/Y for
	// this child (it depends on b.Flow, which the child itself can't see).
	for _, child := range flowChildren {
		child.stretchedX = false
		child.stretchedY = false

		// stretch children on line, capped to their own MaxSize
		if child.LineResize == ResizeStretch {
			if b.Flow == FlowHorizontal {
				child.Size.X = clampMax(max(distributedSpace, child.MinSize.X), child.MaxSize.X)
				child.stretchedX = true
			} else {
				child.Size.Y = clampMax(max(distributedSpace, child.MinSize.Y), child.MaxSize.Y)
				child.stretchedY = true
			}
		}

		// stretch children on cross line (parpendicular to flow), capped to their own MaxSize
		if child.CrossResize == ResizeStretch {
			if b.Flow == FlowHorizontal {
				child.Size.Y = clampMax(b.Size.Y-(b.Padding.Top+b.Padding.Bottom), child.MaxSize.Y)
				child.stretchedY = true
			} else {
				child.Size.X = clampMax(b.Size.X-(b.Padding.Left+b.Padding.Right), child.MaxSize.X)
				child.stretchedX = true
			}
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
		if i > 0 {
			size += gap
		}
		size += lineSize
	}
	return size
}

// lineCrossSize is the largest cross-axis size among a line's children.
func lineCrossSize(line []*Box, flow FlowDirection) int {
	var size int
	for _, child := range line {
		crossSize := child.Size.Y
		if flow != FlowHorizontal {
			crossSize = child.Size.X
		}
		size = max(size, crossSize)
	}
	return size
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
		return size/2 - childrenSize/2
	default:
		return padNear
	}
}

// measureWrapPositionsPass positions children across multiple lines (rows for
// horizontal flow, columns for vertical flow) instead of a single one. LineAlign
// applies independently within each line; CrossAlign applies to the stack of
// lines as a whole, same as childrenSize/parentOffset does for the single-line case.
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

		var lineOffset int
		if b.Flow == FlowHorizontal {
			lineOffset = axisAlignOffset(b.LineAlign, b.Size.X, lineSize, b.Padding.Left, b.Padding.Right) - b.ScrollOffset.X
		} else {
			lineOffset = axisAlignOffset(b.LineAlign, b.Size.Y, lineSize, b.Padding.Top, b.Padding.Bottom) - b.ScrollOffset.Y
		}

		var siblingOffset int
		for _, child := range line {
			if b.Flow == FlowHorizontal {
				child.Position.X = b.Position.X + lineOffset + siblingOffset
				child.Position.Y = b.Position.Y + crossOffset
				siblingOffset += child.Size.X + b.Gap
			} else {
				child.Position.Y = b.Position.Y + lineOffset + siblingOffset
				child.Position.X = b.Position.X + crossOffset
				siblingOffset += child.Size.Y + b.Gap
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

	if b.Overflow == OverflowWrap {
		b.measureWrapPositionsPass()
		return
	}

	var siblingOffset int
	var parentOffset Vec2i
	var childrenSize Vec2i

	// measure the total children size after calculating their total sizes, including
	//	the stretch distribution and the gaps.
	flowChildren := b.flowChildren()
	for _, child := range flowChildren {
		if b.Flow == FlowHorizontal {
			childrenSize.X += child.Size.X + b.Gap
			if childrenSize.Y < child.Size.Y {
				childrenSize.Y = child.Size.Y
			}
		} else {
			childrenSize.Y += child.Size.Y + b.Gap
			if childrenSize.X < child.Size.X {
				childrenSize.X = child.Size.X
			}
		}
	}

	// remove latest gap (fence post problem)
	if len(flowChildren) > 0 {
		if b.Flow == FlowHorizontal {
			childrenSize.X -= b.Gap
		} else {
			childrenSize.Y -= b.Gap
		}
	}

	// The parentOffset is the origin point for every child in parent. LineAlign always
	// governs the flow axis and CrossAlign the perpendicular one, so only the axis
	// mapping needs to branch on Flow - the alignment math itself is axis-agnostic.
	if b.Flow == FlowHorizontal {
		parentOffset.X = axisAlignOffset(b.LineAlign, b.Size.X, childrenSize.X, b.Padding.Left, b.Padding.Right)
		parentOffset.Y = axisAlignOffset(b.CrossAlign, b.Size.Y, childrenSize.Y, b.Padding.Top, b.Padding.Bottom)
	} else {
		parentOffset.Y = axisAlignOffset(b.LineAlign, b.Size.Y, childrenSize.Y, b.Padding.Top, b.Padding.Bottom)
		parentOffset.X = axisAlignOffset(b.CrossAlign, b.Size.X, childrenSize.X, b.Padding.Left, b.Padding.Right)
	}

	// Move each child to its position relative to its parent and its sibblings,
	for _, child := range flowChildren {
		if b.Flow == FlowHorizontal {
			child.Position.X = b.Position.X + parentOffset.X + siblingOffset - b.ScrollOffset.X
			child.Position.Y = b.Position.Y + parentOffset.Y - b.ScrollOffset.Y
			siblingOffset += child.Size.X + b.Gap
		} else {
			child.Position.Y = b.Position.Y + parentOffset.Y + siblingOffset - b.ScrollOffset.Y
			child.Position.X = b.Position.X + parentOffset.X - b.ScrollOffset.X
			siblingOffset += child.Size.Y + b.Gap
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

// FindScrollableAt returns the innermost scrollable box containing pt, or nil.
func (b *Box) FindScrollableAt(pt Vec2i) *Box {
	if !b.Contains(pt) {
		return nil
	}

	for _, child := range b.Children {
		if found := child.FindScrollableAt(pt); found != nil {
			return found
		}
	}

	// a wrap container can still overflow its cross axis (more lines than fit),
	// so it's scrollable too, same as a plain OverflowScroll box.
	if b.Overflow == OverflowScroll || b.Overflow == OverflowWrap {
		return b
	}
	return nil
}

func (b *Box) MeasureLayout(textEngine *ttf.TextEngine) {
	b.measureFixedSizesPass(textEngine)
	b.stretchPass()
	b.wrapPass()
	b.measurePositionsPass()
}

func makeUI(font *ttf.Font, happyFaceTexture *sdl.GPUTexture, happyFaceSize Vec2i) *Box {
	// paragraph wraps to root's width and grows tall enough to fit however many
	// lines that takes - both driven entirely by its own content, independent of
	// its sibling below, so there's no risk of the sibling's stretch allocation
	// being computed against a stale pre-wrap estimate.
	paragraph := &Box{
		Name:        "paragraph",
		Color:       Color{R: 40, G: 40, B: 48, A: 255},
		Text:        "This paragraph wraps to fit the window's width and grows taller as needed - resize the window to see it rewrap and the grid below reflow to make room.",
		Font:        font,
		TextColor:   Color{R: 230, G: 230, B: 230, A: 255},
		CrossResize: ResizeStretch,
		Overflow:    OverflowWrap,
		Padding:     Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
	}

	children1 := make([]*Box, 0, 20)
	for i := range cap(children1) {
		item := &Box{
			Name:     fmt.Sprintf("Item%d", i),
			Color:    Color{R: uint8(60 + i), G: uint8(60 + i), B: uint8(60 + i), A: 255},
			MinSize:  Vec2i{X: 40, Y: 40},
			Flow:     FlowHorizontal,
			Children: []*Box{},
		}
		children1 = append(children1, item)
	}

	// badge sits on top of the wrapped grid without consuming flow space or
	// affecting where any of the items above are placed. Anchored top-left (the
	// default), so Offset is measured inward from the top-left corner.
	badge := &Box{
		Name:         "badge",
		Color:        Color{R: 220, G: 60, B: 60, A: 255},
		MinSize:      Vec2i{X: 24, Y: 24},
		PositionMode: PositionAbsolute,
		Offset:       Vec2i{X: 60, Y: 60},
	}
	children1 = append(children1, badge)

	// cornerBadge is anchored to the bottom-right corner instead, to exercise
	// AnchorX/AnchorY: Offset is measured inward from that far edge.
	cornerBadge := &Box{
		Name:         "cornerBadge",
		Color:        Color{R: 60, G: 160, B: 220, A: 255},
		MinSize:      Vec2i{X: 24, Y: 24},
		PositionMode: PositionAbsolute,
		AnchorX:      AlignEnd,
		AnchorY:      AlignEnd,
		Offset:       Vec2i{X: 10, Y: 10},
	}
	children1 = append(children1, cornerBadge)

	iconBox := &Box{
		Name:           "happyFace",
		GPUTexture:     happyFaceTexture,
		GPUTextureSize: happyFaceSize,
		MaxSize:        Vec2i{X: 40, Y: 40},
	}
	children1 = append(children1, iconBox)

	a := &Box{
		Name:        "a",
		Color:       Color{R: 50, G: 50, B: 60, A: 255},
		Flow:        FlowHorizontal,
		LineAlign:   AlignStart,
		CrossAlign:  AlignStart,
		CrossResize: ResizeStretch,
		Overflow:    OverflowWrap,
		Children:    children1,
		Padding:     Rect4i{Top: 10, Left: 10, Right: 10, Bottom: 10},
		Gap:         10,
	}

	// vItems are taller stacked than vScroll's fixed height allows, so it only
	// overflows on Y - a plain mouse wheel scrolls it vertically, no fallback
	// axis-swap needed (that's only for a box that overflows on X only, like
	// hScroll below).
	vItems := make([]*Box, 0, 10)
	for i := range cap(vItems) {
		vItems = append(vItems, &Box{
			Name:        fmt.Sprintf("vItem%d", i),
			Color:       Color{R: uint8(70 + i*6), G: uint8(90 + i*6), B: 210, A: 255},
			MinSize:     Vec2i{X: 60, Y: 40},
			CrossResize: ResizeStretch,
		})
	}
	vScroll := &Box{
		Name:       "vScroll",
		Color:      Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       FlowVertical,
		LineAlign:  AlignStart,
		CrossAlign: AlignStart,
		MinSize:    Vec2i{X: 460, Y: 120},
		MaxSize:    Vec2i{X: 460, Y: 120},
		Overflow:   OverflowScroll,
		Padding:    Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children:   vItems,
	}

	// hItems are laid out wider than hScroll's fixed width allows, so it only
	// overflows on X - this is the case the wheel handler's fallback exists
	// for: a plain vertical wheel gesture scrolls the X axis since there's no
	// Y overflow to scroll instead.
	hItems := make([]*Box, 0, 12)
	for i := range cap(hItems) {
		hItems = append(hItems, &Box{
			Name:        fmt.Sprintf("hItem%d", i),
			Color:       Color{R: 210, G: uint8(90 + i*6), B: uint8(70 + i*6), A: 255},
			MinSize:     Vec2i{X: 60, Y: 60},
			CrossResize: ResizeStretch,
		})
	}
	hScroll := &Box{
		Name:       "hScroll",
		Color:      Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       FlowHorizontal,
		LineAlign:  AlignStart,
		CrossAlign: AlignStart,
		MinSize:    Vec2i{X: 460, Y: 80},
		MaxSize:    Vec2i{X: 460, Y: 80},
		Overflow:   OverflowScroll,
		Padding:    Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children:   hItems,
	}

	root := &Box{
		Name:     "root",
		Color:    Color{R: 30, G: 30, B: 30, A: 255},
		Flow:     FlowVertical,
		MinSize:  Vec2i{X: 500, Y: 700},
		MaxSize:  Vec2i{X: 500, Y: 700},
		Padding:  Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:      10,
		Children: []*Box{paragraph, a, vScroll, hScroll},
	}
	return root
}

func main() {
	defer binsdl.Load().Unload()
	defer sdl.Quit()

	if err := ttf.LoadLibrary("/usr/local/lib/libSDL3_ttf.so"); err != nil {
		panic(err)
	}
	defer ttf.CloseLibrary()

	// binimg bundles an SDL3_image binary built against the exact same SDL3 core
	// binsdl bundles above - unlike a system-installed/self-compiled
	// libSDL3_image.so, it's guaranteed ABI-compatible with it.
	defer binimg.Load().Unload()

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		panic(err)
	}

	if err := ttf.Init(); err != nil {
		panic(err)
	}
	defer ttf.Quit()

	font, err := ttf.OpenFont("ADLaMDisplay-Regular.ttf", 18)
	if err != nil {
		panic(err)
	}
	defer font.Close()

	ctx, err := NewGPUContext("Flexbox", 500, 700)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	happyFace, happyFaceSize, err := LoadGPUImage(ctx, "happy-sharp.svg")
	if err != nil {
		panic(err)
	}
	defer ctx.Device.ReleaseTexture(happyFace)

	ui := makeUI(font, happyFace, happyFaceSize)
	defer ui.Destroy()
	ui.MeasureLayout(ctx.TextEngine)
	// ui.Debug(0)

	sdl.RunLoop(func() error {
		var event sdl.Event

		for sdl.PollEvent(&event) {
			if event.Type == sdl.EVENT_QUIT {
				return sdl.EndLoop
			}

			if event.Type == sdl.EVENT_WINDOW_RESIZED {
				ui.MinSize.X = int(event.WindowEvent().Data1)
				ui.MinSize.Y = int(event.WindowEvent().Data2)
				ui.MaxSize.X = int(event.WindowEvent().Data1)
				ui.MaxSize.Y = int(event.WindowEvent().Data2)
				ui.MeasureLayout(ctx.TextEngine)
				//fmt.Println("================================")
				//ui.Debug(0)
			}

			if event.Type == sdl.EVENT_MOUSE_WHEEL {
				wheel := event.MouseWheelEvent()
				pt := Vec2i{X: int(wheel.MouseX), Y: int(wheel.MouseY)}
				if target := ui.FindScrollableAt(pt); target != nil {
					dx, dy := wheel.X, wheel.Y

					// a box with no vertical overflow can't scroll on Y, so a
					// plain vertical wheel gesture scrolls X instead (matches
					// how browsers/most UI toolkits handle wheel-over-a-
					// horizontally-scrollable-only area)
					if target.ContentSize.Y <= target.Size.Y && target.ContentSize.X > target.Size.X {
						dx, dy = dy, 0
					}

					target.ScrollOffset.X -= int(dx * scrollSpeed)
					target.ScrollOffset.Y -= int(dy * scrollSpeed)
					ui.MeasureLayout(ctx.TextEngine)
				}
			}
		}

		cmdbuf, err := ctx.Device.AcquireCommandBuffer()
		if err != nil {
			return err
		}
		swap, err := cmdbuf.WaitAndAcquireGPUSwapchainTexture(ctx.Window)
		if err != nil {
			return err
		}
		if swap != nil {
			screenW, screenH, err := ctx.Window.SizeInPixels()
			if err != nil {
				return err
			}
			screen := Vec2i{X: int(screenW), Y: int(screenH)}

			// text vertex/index data is uploaded via a copy pass, which can't
			// run inside a render pass - must happen first.
			textResources := ui.PrepareTextDraws(ctx, cmdbuf)

			pass := cmdbuf.BeginRenderPass([]sdl.GPUColorTargetInfo{{
				Texture:    swap.Texture,
				ClearColor: sdl.FColor{R: 0, G: 0, B: 0, A: 1},
				LoadOp:     sdl.GPU_LOADOP_CLEAR,
				StoreOp:    sdl.GPU_STOREOP_STORE,
			}}, nil)

			ui.Render(ctx, cmdbuf, pass, screen, nil)

			pass.End()

			if err := cmdbuf.Submit(); err != nil {
				return err
			}
			for _, res := range textResources {
				res.Release(ctx.Device)
			}
			return nil
		}

		return cmdbuf.Submit()
	})
}
