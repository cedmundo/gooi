package main

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/sdl"
)

type FlowDirection string
type Alignment string
type ResizeMode string
type OverflowMode string

type Color struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

type Vec2i struct {
	X int
	Y int
}

type Rect4i struct {
	Top    int
	Bottom int
	Left   int
	Right  int
}

type Box struct {
	Color         Color
	Flow          FlowDirection
	Gap           int
	Position      Vec2i
	Size          Vec2i
	MinSize       Vec2i
	MaxSize       Vec2i
	Padding       Rect4i
	LineAlign     Alignment
	CrossAlign    Alignment
	LineResize    ResizeMode
	CrossResize   ResizeMode
	LineOverflow  OverflowMode
	CrossOverflow OverflowMode
	Children      []*Box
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
)

const (
	OverflowClip OverflowMode = "clip"
	OverflowWrap              = "wrap"
)

func (c *Color) String() string {
	return fmt.Sprintf("(%d, %d, %d, %d)", c.R, c.G, c.B, c.A)
}

func (v *Vec2i) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

func (b *Box) String() string {
	return fmt.Sprintf("box[color=%s pos=%s size=%s min_size=%s max_size=%s]\n",
		b.Color.String(), b.Position.String(), b.Size.String(), b.MinSize.String(), b.MaxSize.String())
}

func (b *Box) Debug(depth int) {
	for range depth {
		fmt.Printf("  ")
	}

	fmt.Printf(b.String())
	for _, child := range b.Children {
		child.Debug(depth + 1)
	}
}

func (b *Box) Render(renderer *sdl.Renderer, parent *Box) {
	renderer.SetDrawColor(b.Color.R, b.Color.G, b.Color.B, b.Color.A)
	renderer.RenderFillRect(&sdl.FRect{
		X: float32(b.Position.X),
		Y: float32(b.Position.Y),
		W: float32(b.Size.X),
		H: float32(b.Size.Y),
	})

	for _, child := range b.Children {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(b.Position.X),
			Y: int32(b.Position.Y),
			W: int32(b.Size.X),
			H: int32(b.Size.Y),
		})
		child.Render(renderer, b)
	}

	if parent != nil {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(parent.Position.X),
			Y: int32(parent.Position.Y),
			W: int32(parent.Size.X),
			H: int32(parent.Size.Y),
		})
	}
}

func (b *Box) measureFixedSizesPass() {
	var measure Vec2i

	// measure each child with gap
	for _, child := range b.Children {
		child.measureFixedSizesPass()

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

	// add parent paddings
	measure.X += b.Padding.Left + b.Padding.Right
	measure.Y += b.Padding.Top + b.Padding.Bottom

	// remove latest gap
	if len(b.Children) > 0 {
		if b.Flow == FlowHorizontal {
			measure.X -= b.Gap
		} else {
			measure.Y -= b.Gap
		}
	}

	b.Size.X = max(b.MinSize.X, measure.X)
	if b.MaxSize.X > 0 {
		if b.Size.X > b.MaxSize.X {
			fmt.Println("x overflow detected for ", b.String())
		}
		b.Size.X = min(b.Size.X, b.MaxSize.X)
	}

	b.Size.Y = max(b.MinSize.Y, measure.Y)
	if b.MaxSize.Y > 0 {
		if b.Size.Y > b.MaxSize.Y {
			fmt.Println("y overflow detected for ", b.String())
		}
		b.Size.Y = min(b.Size.Y, b.MaxSize.Y)
	}
}

func (b *Box) stretchPass() {
	var stretchedChildren int
	var remainingSpace int

	// remove container padding
	if b.Flow == FlowHorizontal {
		remainingSpace = b.Size.X - (b.Padding.Left + b.Padding.Right)
	} else {
		remainingSpace = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
	}

	// calculate remainingSpace by subtracting the sizes of children
	for _, child := range b.Children {
		// how many children will need space
		if child.LineResize == ResizeStretch {
			stretchedChildren += 1
			remainingSpace -= b.Gap
		} else {
			// how much space (fixed) children are taking
			if child.Flow == FlowHorizontal {
				remainingSpace -= child.Size.X + b.Gap
			} else {
				remainingSpace -= child.Size.Y + b.Gap
			}
		}
	}

	// Remove last gap
	if len(b.Children) > 0 {
		remainingSpace += b.Gap
	}

	// get the total distributed space dividing the remaining space by stretched children
	var distributedSpace int
	if stretchedChildren > 0 {
		distributedSpace = remainingSpace / stretchedChildren
	}

	// 1.set the sizes of the stretched children to the distributed space on line
	// 2.set the sizes of the stretched children to parent size on cross
	for _, child := range b.Children {
		// stretch children on line
		if child.LineResize == ResizeStretch {
			if b.Flow == FlowHorizontal {
				child.Size.X = max(distributedSpace, child.MinSize.X)
			} else {
				child.Size.Y = max(distributedSpace, child.MinSize.Y)
			}
		}

		// stretch children on cross line (parpendicular to flow)
		if child.CrossResize == ResizeStretch {
			if b.Flow == FlowHorizontal {
				child.Size.Y = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
			} else {
				child.Size.X = b.Size.X - (b.Padding.Left + b.Padding.Right)
			}
		}

		child.stretchPass()
	}
}

func (b *Box) measurePositionsPass() {
	var siblingOffset int
	var parentOffset Vec2i
	var childrenSize Vec2i
	for _, child := range b.Children {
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

	// remove latest gap
	if len(b.Children) > 0 {
		if b.Flow == FlowHorizontal {
			childrenSize.X -= b.Gap
		} else {
			childrenSize.Y -= b.Gap
		}
	}

	if b.Flow == FlowHorizontal {
		if b.LineAlign == AlignEnd {
			parentOffset.X = b.Size.X - childrenSize.X - b.Padding.Right
		} else if b.LineAlign == AlignCenter {
			parentOffset.X = b.Size.X/2 - childrenSize.X/2
		} else {
			parentOffset.X = b.Padding.Left
		}

		if b.CrossAlign == AlignEnd {
			parentOffset.Y = b.Size.Y - childrenSize.Y - b.Padding.Bottom
		} else if b.CrossAlign == AlignCenter {
			parentOffset.Y = b.Size.Y/2 - childrenSize.Y/2
		} else {
			parentOffset.Y = b.Padding.Top
		}
	} else {
		if b.LineAlign == AlignEnd {
			parentOffset.Y = b.Size.Y - childrenSize.Y - b.Padding.Bottom
		} else if b.LineAlign == AlignCenter {
			parentOffset.Y = b.Size.Y/2 - childrenSize.Y/2
		} else {
			parentOffset.Y = b.Padding.Top
		}

		if b.CrossAlign == AlignEnd {
			parentOffset.X = b.Size.X - childrenSize.X - b.Padding.Right
		} else if b.CrossAlign == AlignCenter {
			parentOffset.X = b.Size.X/2 - childrenSize.X/2
		} else {
			parentOffset.X = b.Padding.Left
		}
	}

	for _, child := range b.Children {
		if b.Flow == FlowHorizontal {
			child.Position.X = b.Position.X + parentOffset.X + siblingOffset
			child.Position.Y = b.Position.Y + parentOffset.Y
			siblingOffset += child.Size.X + b.Gap
		} else {
			child.Position.Y = b.Position.Y + parentOffset.Y + siblingOffset
			child.Position.X = b.Position.X + parentOffset.X
			siblingOffset += child.Size.Y + b.Gap
		}

		child.measurePositionsPass()
	}
}

func (b *Box) MeasureLayout() {
	b.measureFixedSizesPass()
	b.stretchPass()
	b.measurePositionsPass()
}

func makeUI() *Box {
	children1 := make([]*Box, 0, 50)
	for i := range 100 {
		c := &Box{
			Color:      Color{R: uint8(60 + i), G: uint8(60 + i), B: uint8(60 + i), A: 255},
			MinSize:    Vec2i{X: 40, Y: 40},
			Flow:       FlowHorizontal,
			LineResize: ResizeStretch,
			Children:   []*Box{},
		}
		children1 = append(children1, c)
	}

	children2 := make([]*Box, 0, 50)
	for i := range 100 {
		c := &Box{
			Color:      Color{R: uint8(60 + i), G: uint8(60 + i), B: uint8(60 + i), A: 255},
			MinSize:    Vec2i{X: 40, Y: 40},
			Flow:       FlowHorizontal,
			LineResize: ResizeStretch,
			Children:   []*Box{},
		}
		children2 = append(children2, c)
	}

	a := &Box{
		Color:        Color{R: 50, G: 50, B: 50, A: 255},
		Flow:         FlowHorizontal,
		LineAlign:    AlignStart,
		CrossAlign:   AlignStart,
		LineResize:   ResizeStretch,
		CrossResize:  ResizeStretch,
		LineOverflow: OverflowClip,
		Children:     children1,
		Padding:      Rect4i{Top: 10, Left: 10, Right: 10, Bottom: 10},
		Gap:          10,
	}

	b := &Box{
		Color:        Color{R: 50, G: 50, B: 50, A: 255},
		Flow:         FlowHorizontal,
		LineAlign:    AlignStart,
		CrossAlign:   AlignStart,
		LineResize:   ResizeStretch,
		CrossResize:  ResizeStretch,
		LineOverflow: OverflowClip,
		Children:     children2,
		Padding:      Rect4i{Top: 10, Left: 10, Right: 10, Bottom: 10},
		Gap:          10,
	}

	container := &Box{
		Color:        Color{R: 40, G: 40, B: 40, A: 255},
		Flow:         FlowHorizontal,
		LineAlign:    AlignStart,
		CrossAlign:   AlignStart,
		LineResize:   ResizeStretch,
		CrossResize:  ResizeStretch,
		LineOverflow: OverflowClip,
		Padding:      Rect4i{Top: 10, Left: 10, Right: 10, Bottom: 10},
		Gap:          10,
		Children:     []*Box{a, b},
	}

	root := &Box{
		Color:    Color{R: 30, G: 30, B: 30, A: 255},
		Flow:     FlowVertical,
		MinSize:  Vec2i{X: 500, Y: 500},
		MaxSize:  Vec2i{X: 500, Y: 500},
		Padding:  Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Children: []*Box{container},
	}
	return root
}

func main() {
	defer binsdl.Load().Unload()
	defer sdl.Quit()

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		panic(err)
	}

	window, renderer, err := sdl.CreateWindowAndRenderer("Flexbox", 500, 500, sdl.WINDOW_RESIZABLE)
	if err != nil {
		panic(err)
	}
	defer renderer.Destroy()
	defer window.Destroy()

	ui := makeUI()
	ui.MeasureLayout()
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
				ui.MeasureLayout()
				//fmt.Println("================================")
				//ui.Debug(0)
			}
		}

		ui.Render(renderer, nil)
		renderer.Present()
		return nil
	})
}
