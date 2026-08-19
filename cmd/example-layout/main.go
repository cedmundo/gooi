package main

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/bin/binimg"
	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/bin/binttf"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/layout"
)

// fixedNaturalBox is a plain colored box whose natural (pre-shrink) size is
// naturalWidth, independent of its shrink floor minWidth - for a plain leaf
// box, MinSize is normally *both* the natural size and the shrink floor
// (there's nothing else to measure a childless box's content from), which
// would make shrinking invisible in a demo. Giving it an invisible spacer
// child sized naturalWidth is the only way this engine has to separate the
// two: measureFixedSizesPass measures a natural size from children, MinSize
// only sets the floor.
func fixedNaturalBox(name string, color layout.Color, naturalWidth, minWidth int, shrink float32) *layout.Box {
	spacer := &layout.Box{Name: name + "-spacer", MinSize: layout.Vec2i{X: naturalWidth, Y: 1}}
	return &layout.Box{
		Name:     name,
		Color:    color,
		MinSize:  layout.Vec2i{X: minWidth, Y: 44},
		Shrink:   shrink,
		Children: []*layout.Box{spacer},
	}
}

// justifyRow is a fixed-width row of four small blocks under the given
// LineAlign, with a small declared Gap - deliberately kept nonzero so the
// demo also shows Gap acting as a spacing floor under space-between/around/
// evenly, not just the classic zero-gap case.
func justifyRow(name string, align layout.Alignment, color layout.Color) *layout.Box {
	children := make([]*layout.Box, 4)
	for i := range children {
		children[i] = &layout.Box{Name: fmt.Sprintf("%s-%d", name, i), Color: color, MinSize: layout.Vec2i{X: 40, Y: 28}}
	}
	return &layout.Box{
		Name:       name,
		Color:      layout.Color{R: 35, G: 35, B: 45, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  align,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 444, Y: 40},
		MaxSize:    layout.Vec2i{X: 444, Y: 40},
		Gap:        4,
		Children:   children,
	}
}

func makeUI(font, bigFont *ttf.Font, happyFaceTexture *sdl.GPUTexture, happyFaceSize layout.Vec2i) *layout.Box {
	// paragraph wraps to root's width and grows tall enough to fit however many
	// lines that takes - both driven entirely by its own content, independent of
	// its sibling below, so there's no risk of the sibling's stretch allocation
	// being computed against a stale pre-wrap estimate.
	paragraph := &layout.Box{
		Name:        "paragraph",
		Color:       layout.Color{R: 40, G: 40, B: 48, A: 255},
		Text:        "This paragraph wraps to fit the window's width and grows taller as needed - resize the window to see it rewrap and the grid below reflow to make room.",
		Font:        font,
		TextColor:   layout.Color{R: 230, G: 230, B: 230, A: 255},
		CrossResize: layout.ResizeStretch,
		Overflow:    layout.OverflowWrap,
		Padding:     layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
	}

	children1 := make([]*layout.Box, 0, 20)
	for i := range cap(children1) {
		item := &layout.Box{
			Name:     fmt.Sprintf("Item%d", i),
			Color:    layout.Color{R: uint8(60 + i), G: uint8(60 + i), B: uint8(60 + i), A: 255},
			MinSize:  layout.Vec2i{X: 40, Y: 40},
			Flow:     layout.FlowHorizontal,
			Children: []*layout.Box{},
		}
		children1 = append(children1, item)
	}

	// badge sits on top of the wrapped grid without consuming flow space or
	// affecting where any of the items above are placed. Anchored top-left (the
	// default), so Offset is measured inward from the top-left corner.
	badge := &layout.Box{
		Name:         "badge",
		Color:        layout.Color{R: 220, G: 60, B: 60, A: 255},
		MinSize:      layout.Vec2i{X: 24, Y: 24},
		PositionMode: layout.PositionAbsolute,
		Offset:       layout.Vec2i{X: 60, Y: 60},
	}
	children1 = append(children1, badge)

	// cornerBadge is anchored to the bottom-right corner instead, to exercise
	// AnchorX/AnchorY: Offset is measured inward from that far edge.
	cornerBadge := &layout.Box{
		Name:         "cornerBadge",
		Color:        layout.Color{R: 60, G: 160, B: 220, A: 255},
		MinSize:      layout.Vec2i{X: 24, Y: 24},
		PositionMode: layout.PositionAbsolute,
		AnchorX:      layout.AlignEnd,
		AnchorY:      layout.AlignEnd,
		Offset:       layout.Vec2i{X: 10, Y: 10},
	}
	children1 = append(children1, cornerBadge)

	iconBox := &layout.Box{
		Name:           "happyFace",
		GPUTexture:     happyFaceTexture,
		GPUTextureSize: happyFaceSize,
		MaxSize:        layout.Vec2i{X: 40, Y: 40},
	}
	children1 = append(children1, iconBox)

	a := &layout.Box{
		Name:        "a",
		Color:       layout.Color{R: 50, G: 50, B: 60, A: 255},
		Flow:        layout.FlowHorizontal,
		LineAlign:   layout.AlignStart,
		CrossAlign:  layout.AlignStart,
		CrossResize: layout.ResizeStretch,
		Overflow:    layout.OverflowWrap,
		Children:    children1,
		Padding:     layout.Rect4i{Top: 10, Left: 10, Right: 10, Bottom: 10},
		Gap:         10,
	}

	// vItems are taller stacked than vScroll's fixed height allows, so it only
	// overflows on Y - a plain mouse wheel scrolls it vertically, no fallback
	// axis-swap needed (that's only for a box that overflows on X only, like
	// hScroll below).
	vItems := make([]*layout.Box, 0, 10)
	for i := range cap(vItems) {
		vItems = append(vItems, &layout.Box{
			Name:        fmt.Sprintf("vItem%d", i),
			Color:       layout.Color{R: uint8(70 + i*6), G: uint8(90 + i*6), B: 210, A: 255},
			MinSize:     layout.Vec2i{X: 60, Y: 40},
			CrossResize: layout.ResizeStretch,
		})
	}
	vScroll := &layout.Box{
		Name:       "vScroll",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowVertical,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 120},
		MaxSize:    layout.Vec2i{X: 460, Y: 120},
		Overflow:   layout.OverflowScroll,
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children:   vItems,
	}

	// hItems are laid out wider than hScroll's fixed width allows, so it only
	// overflows on X - this is the case the wheel handler's fallback exists
	// for: a plain vertical wheel gesture scrolls the X axis since there's no
	// Y overflow to scroll instead.
	hItems := make([]*layout.Box, 0, 12)
	for i := range cap(hItems) {
		hItems = append(hItems, &layout.Box{
			Name:        fmt.Sprintf("hItem%d", i),
			Color:       layout.Color{R: 210, G: uint8(90 + i*6), B: uint8(70 + i*6), A: 255},
			MinSize:     layout.Vec2i{X: 60, Y: 60},
			CrossResize: layout.ResizeStretch,
		})
	}
	hScroll := &layout.Box{
		Name:       "hScroll",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 80},
		MaxSize:    layout.Vec2i{X: 460, Y: 80},
		Overflow:   layout.OverflowScroll,
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children:   hItems,
	}

	// growDemo: three ResizeStretch children with Grow 1, 2, 1 split the row's
	// free space in that ratio instead of the old always-equal split - the
	// middle one ends up roughly twice as wide as its siblings.
	growDemo := &layout.Box{
		Name:       "growDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 60},
		MaxSize:    layout.Vec2i{X: 460, Y: 60},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			{Name: "grow1", Color: layout.Color{R: 90, G: 200, B: 120, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizeStretch, Grow: 1},
			{Name: "grow2", Color: layout.Color{R: 60, G: 170, B: 100, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizeStretch, Grow: 2},
			{Name: "grow3", Color: layout.Color{R: 90, G: 200, B: 120, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizeStretch, Grow: 1},
		},
	}

	// shrinkDemo: three items with the same 200px natural width (see
	// fixedNaturalBox) but Shrink 1, 3, 1 overflow the row's available space,
	// so the middle one gives up roughly 3x as much width as its siblings to
	// fit - unlike growDemo's Grow, this only has any visible effect because
	// the row is too narrow for the children's natural sizes in the first
	// place.
	shrinkDemo := &layout.Box{
		Name:       "shrinkDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 60},
		MaxSize:    layout.Vec2i{X: 460, Y: 60},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			fixedNaturalBox("shrink1", layout.Color{R: 220, G: 160, B: 60, A: 255}, 200, 60, 1),
			fixedNaturalBox("shrink2", layout.Color{R: 200, G: 120, B: 40, A: 255}, 200, 60, 3),
			fixedNaturalBox("shrink3", layout.Color{R: 220, G: 160, B: 60, A: 255}, 200, 60, 1),
		},
	}

	// pctDemo: three ResizePercent children at 25%/50%/25% of the row's own
	// content width, regardless of how much content they hold - unlike Grow/
	// Shrink, percent doesn't compete for leftover space with siblings, it's
	// just a fixed fraction of the parent.
	pctDemo := &layout.Box{
		Name:       "pctDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 60},
		MaxSize:    layout.Vec2i{X: 460, Y: 60},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			{Name: "pct25a", Color: layout.Color{R: 120, G: 130, B: 220, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizePercent, LinePercent: 0.25},
			{Name: "pct50", Color: layout.Color{R: 90, G: 100, B: 200, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizePercent, LinePercent: 0.5},
			{Name: "pct25b", Color: layout.Color{R: 120, G: 130, B: 220, A: 255}, MinSize: layout.Vec2i{Y: 44}, LineResize: layout.ResizePercent, LinePercent: 0.25},
		},
	}

	// alignSelfDemo: row's own CrossAlign stays AlignStart (top), but two of
	// the four children override it individually via AlignSelf - each item
	// is now positioned independently within the row's full height, not as a
	// shared block, so the taller fourth item doesn't drag the others'
	// "start" position down to match it.
	alignSelfDemo := &layout.Box{
		Name:       "alignSelfDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 100},
		MaxSize:    layout.Vec2i{X: 460, Y: 100},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			{Name: "self-start", Color: layout.Color{R: 220, G: 90, B: 90, A: 255}, MinSize: layout.Vec2i{X: 90, Y: 30}},
			{Name: "self-center", Color: layout.Color{R: 90, G: 200, B: 220, A: 255}, MinSize: layout.Vec2i{X: 90, Y: 30}, AlignSelf: layout.AlignCenter},
			{Name: "self-end", Color: layout.Color{R: 220, G: 200, B: 90, A: 255}, MinSize: layout.Vec2i{X: 90, Y: 30}, AlignSelf: layout.AlignEnd},
			{Name: "self-tall", Color: layout.Color{R: 160, G: 120, B: 220, A: 255}, MinSize: layout.Vec2i{X: 90, Y: 84}},
		},
	}

	// marginDemo: three fixed boxes with different per-side Margin, inside a
	// row with Gap 8 and CrossAlign: AlignCenter - unlike Gap (uniform,
	// parent-controlled spacing between every child), each child's margin is
	// its own space, so the visible gap between margin1 and margin2 is
	// Gap + margin1's right margin + margin2's left margin (8+6+6=20), not
	// just Gap. And CrossAlign centers each child's *margin box* (its own
	// height plus its own top/bottom margin), so margin2's much larger
	// bottom margin pushes its visible box upward relative to its siblings
	// even though all three center under the same rule.
	marginDemo := &layout.Box{
		Name:       "marginDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignCenter,
		MinSize:    layout.Vec2i{X: 460, Y: 80},
		MaxSize:    layout.Vec2i{X: 460, Y: 80},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			{Name: "margin1", Color: layout.Color{R: 220, G: 120, B: 160, A: 255}, MinSize: layout.Vec2i{X: 80, Y: 30}, Margin: layout.Rect4i{Left: 20, Right: 6}},
			{Name: "margin2", Color: layout.Color{R: 180, G: 90, B: 140, A: 255}, MinSize: layout.Vec2i{X: 80, Y: 30}, Margin: layout.Rect4i{Top: 4, Bottom: 24, Left: 6, Right: 6}},
			{Name: "margin3", Color: layout.Color{R: 220, G: 120, B: 160, A: 255}, MinSize: layout.Vec2i{X: 80, Y: 30}, Margin: layout.Rect4i{Top: 10, Bottom: 10, Right: 20}},
		},
	}

	// baselineDemo: CrossAlign: AlignBaseline aligns each child's own text
	// baseline instead of its box edges - bigText (a larger font size) and
	// smallText (the regular one) sit so their glyph baselines line up
	// exactly, even though their boxes are very different heights. plainBox
	// has no text of its own, so it synthesizes a baseline at its bottom
	// edge (same as CSS for a non-text element), which lines up with the
	// same baseline. centeredBox opts out via AlignSelf: AlignCenter, to
	// contrast against its baseline-aligned siblings - it centers in the
	// row's full height instead of following the shared baseline.
	baselineDemo := &layout.Box{
		Name:       "baselineDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowHorizontal,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignBaseline,
		MinSize:    layout.Vec2i{X: 460, Y: 90},
		MaxSize:    layout.Vec2i{X: 460, Y: 90},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        16,
		Children: []*layout.Box{
			{Name: "bigText", Text: "Big", Font: bigFont, TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255}},
			{Name: "smallText", Text: "small text", Font: font, TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255}},
			{Name: "plainBox", Color: layout.Color{R: 220, G: 90, B: 90, A: 255}, MinSize: layout.Vec2i{X: 40, Y: 30}},
			{Name: "centeredBox", Color: layout.Color{R: 90, G: 200, B: 220, A: 255}, MinSize: layout.Vec2i{X: 24, Y: 60}, AlignSelf: layout.AlignCenter},
		},
	}

	// justifyDemo stacks three rows of four identical-sized blocks, one per
	// space-* LineAlign mode, so the different distribution patterns (and Gap
	// acting as a spacing floor under all three) are directly comparable.
	// zIndexDemo: three overlapping absolute-positioned squares, cascaded
	// diagonally. Without ZIndex, paint order would just follow Children's
	// array order (z-red first/bottommost, z-blue last/topmost). z-red is
	// declared first but has the highest ZIndex (2), so it paints last and
	// ends up fully on top despite that - directly demonstrating that paint
	// order follows ZIndex, not array/declaration order.
	zIndexDemo := &layout.Box{
		Name:    "zIndexDemo",
		Color:   layout.Color{R: 45, G: 45, B: 55, A: 255},
		MinSize: layout.Vec2i{X: 460, Y: 90},
		MaxSize: layout.Vec2i{X: 460, Y: 90},
		Padding: layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Children: []*layout.Box{
			{Name: "z-red", Color: layout.Color{R: 220, G: 80, B: 80, A: 255}, MinSize: layout.Vec2i{X: 60, Y: 60}, PositionMode: layout.PositionAbsolute, Offset: layout.Vec2i{X: 0, Y: 0}, ZIndex: 2},
			{Name: "z-green", Color: layout.Color{R: 90, G: 200, B: 120, A: 255}, MinSize: layout.Vec2i{X: 60, Y: 60}, PositionMode: layout.PositionAbsolute, Offset: layout.Vec2i{X: 30, Y: 15}, ZIndex: 1},
			{Name: "z-blue", Color: layout.Color{R: 90, G: 140, B: 220, A: 255}, MinSize: layout.Vec2i{X: 60, Y: 60}, PositionMode: layout.PositionAbsolute, Offset: layout.Vec2i{X: 60, Y: 30}, ZIndex: 0},
		},
	}

	// tableDemo: a 3-column table with deliberately uneven cell sizes per
	// column (40/90/60, cycling row heights 30/50/30) so each column/row's
	// independent auto-sizing is directly visible - unlike the icon grid's
	// wrap-based layout, columns here actually line up across rows even
	// though the cells aren't uniform. Exercises both stretch and scroll at
	// once, in opposite axes: CrossResize: ResizeStretch (like paragraph/a
	// above) stretches the table to root's full content width, demonstrating
	// distributeTableStretch (the 40/90/60 column ratio is preserved, just
	// scaled up, not an even 3-way split) - while a fixed MinSize/MaxSize.Y
	// smaller than the natural 6-row content height, plus
	// Overflow: OverflowScroll, makes it scroll vertically instead of
	// growing to fit every row (same FindScrollableAt/wheel-handler/
	// scissor-clip machinery vScroll already exercises - a table needed no
	// special-casing there, only measureTablePositionsPass already
	// subtracting ScrollOffset like every other position pass).
	tableColWidths := []int{40, 90, 60}
	tableRowHeights := []int{30, 50, 30}
	const tableRows = 6
	tableCells := make([]*layout.Box, 0, 3*tableRows)
	for row := range tableRows {
		for col := range 3 {
			shade := uint8(60 + (row%3)*40 + col*15)
			tableCells = append(tableCells, &layout.Box{
				Name:    fmt.Sprintf("cell-%d-%d", row, col),
				Color:   layout.Color{R: shade, G: shade + 40, B: shade + 80, A: 255},
				MinSize: layout.Vec2i{X: tableColWidths[col], Y: tableRowHeights[row%3]},
			})
		}
	}
	tableDemo := &layout.Box{
		Name:        "tableDemo",
		Color:       layout.Color{R: 45, G: 45, B: 55, A: 255},
		Columns:     3,
		Gap:         6,
		Padding:     layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		CrossResize: layout.ResizeStretch,
		Overflow:    layout.OverflowScroll,
		MinSize:     layout.Vec2i{Y: 140},
		MaxSize:     layout.Vec2i{Y: 140},
		Children:    tableCells,
	}

	justifyDemo := &layout.Box{
		Name:       "justifyDemo",
		Color:      layout.Color{R: 45, G: 45, B: 55, A: 255},
		Flow:       layout.FlowVertical,
		LineAlign:  layout.AlignStart,
		CrossAlign: layout.AlignStart,
		MinSize:    layout.Vec2i{X: 460, Y: 152},
		MaxSize:    layout.Vec2i{X: 460, Y: 152},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
		Gap:        8,
		Children: []*layout.Box{
			justifyRow("justify-between", layout.AlignSpaceBetween, layout.Color{R: 90, G: 170, B: 220, A: 255}),
			justifyRow("justify-around", layout.AlignSpaceAround, layout.Color{R: 220, G: 140, B: 90, A: 255}),
			justifyRow("justify-evenly", layout.AlignSpaceEvenly, layout.Color{R: 150, G: 200, B: 100, A: 255}),
		},
	}

	root := &layout.Box{
		Name:     "root",
		Color:    layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:     layout.FlowVertical,
		MinSize:  layout.Vec2i{X: 500, Y: 1630},
		MaxSize:  layout.Vec2i{X: 500, Y: 1630},
		Padding:  layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:      10,
		Children: []*layout.Box{paragraph, a, vScroll, hScroll, growDemo, shrinkDemo, pctDemo, alignSelfDemo, justifyDemo, marginDemo, baselineDemo, zIndexDemo, tableDemo},
	}
	return root
}

func main() {
	defer binsdl.Load().Unload()
	defer sdl.Quit()

	// satellite libraries
	defer binttf.Load().Unload()
	defer binimg.Load().Unload()

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		panic(err)
	}

	if err := ttf.Init(); err != nil {
		panic(err)
	}
	defer ttf.Quit()

	font, err := ttf.OpenFont("resources/ADLaMDisplay-Regular.ttf", 18)
	if err != nil {
		panic(err)
	}
	defer font.Close()

	// bigFont only exists for baselineDemo, to give AlignBaseline two
	// different font sizes to visibly line up.
	bigFont, err := ttf.OpenFont("resources/ADLaMDisplay-Regular.ttf", 34)
	if err != nil {
		panic(err)
	}
	defer bigFont.Close()

	ctx, err := layout.NewGPUContext("Flexbox", 500, 1630)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	happyFace, happyFaceSize, err := layout.LoadGPUImage(ctx, "resources/happy-sharp.svg")
	if err != nil {
		panic(err)
	}
	defer ctx.Device.ReleaseTexture(happyFace)

	ui := makeUI(font, bigFont, happyFace, happyFaceSize)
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
				pt := layout.Vec2i{X: int(wheel.MouseX), Y: int(wheel.MouseY)}
				if target := ui.FindScrollableAt(pt); target != nil {
					dx, dy := wheel.X, wheel.Y

					// a box with no vertical overflow can't scroll on Y, so a
					// plain vertical wheel gesture scrolls X instead (matches
					// how browsers/most UI toolkits handle wheel-over-a-
					// horizontally-scrollable-only area)
					if target.ContentSize.Y <= target.Size.Y && target.ContentSize.X > target.Size.X {
						dx, dy = dy, 0
					}

					target.ScrollOffset.X -= int(dx * layout.ScrollSpeed)
					target.ScrollOffset.Y -= int(dy * layout.ScrollSpeed)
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
			screen := layout.Vec2i{X: int(screenW), Y: int(screenH)}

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
