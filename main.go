package main

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/sdl"
)

type FlowDirection string
type Alignment string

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
	Color      Color
	Flow       FlowDirection
	Gap        int
	Position   Vec2i
	Size       Vec2i
	MinSize    Vec2i
	Padding    Rect4i
	LineAlign  Alignment
	CrossAlign Alignment
	Children   []*Box
}

const (
	FlowVertical   FlowDirection = "vertical"
	FlowHorizontal               = "horizontal"
)

const (
	AlignStart   Alignment = "start"
	AlignCenter            = "center"
	AlignEnd               = "end"
	AlignStretch           = "stretch"
)

func (c *Color) String() string {
	return fmt.Sprintf("(%d, %d, %d, %d)", c.R, c.G, c.B, c.A)
}

func (v *Vec2i) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

func (b *Box) Debug(depth int) {
	for range depth {
		fmt.Printf("  ")
	}

	fmt.Printf("box[color=%s pos=%s size=%s]\n", b.Color.String(), b.Position.String(), b.Size.String())
	for _, child := range b.Children {
		child.Debug(depth + 1)
	}
}

func (b *Box) Render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(b.Color.R, b.Color.G, b.Color.B, b.Color.A)
	renderer.RenderFillRect(&sdl.FRect{
		X: float32(b.Position.X),
		Y: float32(b.Position.Y),
		W: float32(b.Size.X),
		H: float32(b.Size.Y),
	})

	for _, child := range b.Children {
		child.Render(renderer)
	}
}

func (b *Box) measureFixedSizesPass() {
	var measure Vec2i
	for _, child := range b.Children {
		child.measureFixedSizesPass()

		if b.Flow == FlowHorizontal {
			measure.X += child.Size.X
			if child.Size.Y > measure.Y {
				measure.Y = child.Size.Y
			}
		} else {
			measure.Y += child.Size.Y
			if child.Size.X > measure.X {
				measure.X = child.Size.X
			}
		}
	}

	measure.X += b.Padding.Left + b.Padding.Right
	measure.Y += b.Padding.Top + b.Padding.Bottom

	b.Size.X = max(b.MinSize.X, measure.X)
	b.Size.Y = max(b.MinSize.Y, measure.Y)
}

func (b *Box) stretchPass() {
	var stretchedChildren int
	var remainingSpace int
	if b.Flow == FlowHorizontal {
		remainingSpace = b.Size.X - (b.Padding.Left + b.Padding.Right)
	} else {
		remainingSpace = b.Size.Y - (b.Padding.Top + b.Padding.Bottom)
	}

	// calculate remainingSpace by subtracting the sizes of children
	for _, child := range b.Children {
		// how many children will need space
		if child.LineAlign == AlignStretch {
			stretchedChildren += 1
		} else {
			// how much space (fixed) children are taking
			if child.Flow == FlowHorizontal {
				remainingSpace -= child.Size.X
			} else {
				remainingSpace -= child.Size.Y
			}
		}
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
		if child.LineAlign == AlignStretch {
			if b.Flow == FlowHorizontal {
				child.Size.X = max(distributedSpace, child.MinSize.X)
			} else {
				child.Size.Y = max(distributedSpace, child.MinSize.Y)
			}
		}

		// stretch children on cross line (parpendicular to flow)
		if child.CrossAlign == AlignStretch {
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
		childrenSize.X += child.Size.X
		childrenSize.Y += child.Size.Y
	}

	if b.Flow == FlowHorizontal {
		if b.LineAlign == AlignEnd {
			parentOffset.X = b.Size.X - childrenSize.X
		} else if b.LineAlign == AlignCenter {
			parentOffset.X = b.Size.X/2 - childrenSize.X/2
		}

		if b.CrossAlign == AlignEnd {
			parentOffset.Y = b.Size.Y - childrenSize.Y
		} else if b.CrossAlign == AlignCenter {
			parentOffset.Y = b.Size.Y/2 - childrenSize.Y/2
		}
	} else {
		if b.LineAlign == AlignEnd {
			parentOffset.Y = b.Size.Y - childrenSize.Y
		} else if b.LineAlign == AlignCenter {
			parentOffset.Y = b.Size.Y/2 - childrenSize.Y/2
		}

		if b.CrossAlign == AlignEnd {
			parentOffset.X = b.Size.X - childrenSize.X
		} else if b.CrossAlign == AlignCenter {
			parentOffset.X = b.Size.X/2 - childrenSize.X/2
		}
	}

	parentOffset.X += b.Padding.Left
	parentOffset.Y += b.Padding.Top

	for _, child := range b.Children {
		if b.Flow == FlowHorizontal {
			child.Position.X = b.Position.X + parentOffset.X + siblingOffset
			child.Position.Y = b.Position.Y + parentOffset.Y
			siblingOffset += child.Size.X
		} else {
			child.Position.Y = b.Position.Y + parentOffset.Y + siblingOffset
			child.Position.X = b.Position.X + parentOffset.X
			siblingOffset += child.Size.Y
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
	a := &Box{
		Color:    Color{R: 50, G: 50, B: 50, A: 255},
		MinSize:  Vec2i{X: 30, Y: 30},
		Flow:     FlowHorizontal,
		Children: []*Box{},
	}

	b := &Box{
		Color:    Color{R: 50, G: 50, B: 50, A: 255},
		MinSize:  Vec2i{X: 30, Y: 30},
		Flow:     FlowHorizontal,
		Children: []*Box{},
	}

	c := &Box{
		Color:    Color{R: 50, G: 50, B: 50, A: 255},
		MinSize:  Vec2i{X: 30, Y: 30},
		Flow:     FlowHorizontal,
		Children: []*Box{},
	}

	container := &Box{
		Color:      Color{R: 40, G: 40, B: 40, A: 255},
		MinSize:    Vec2i{X: 100, Y: 100},
		Flow:       FlowHorizontal,
		LineAlign:  AlignStretch,
		CrossAlign: AlignStretch,
		// Padding:    Rect4i{Top: 5, Left: 5, Right: 5, Bottom: 5},
		Children: []*Box{a, b, c},
	}

	root := &Box{
		Color:    Color{R: 30, G: 30, B: 30, A: 255},
		Flow:     FlowVertical,
		MinSize:  Vec2i{X: 500, Y: 500},
		Padding:  Rect4i{Top: 20, Bottom: 20, Left: 20, Right: 20},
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
				ui.MeasureLayout()
				//fmt.Println("================================")
				//ui.Debug(0)
			}
		}

		ui.Render(renderer)
		renderer.Present()
		return nil
	})
}
