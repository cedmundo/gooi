package main

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/bin/binimg"
	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/bin/binttf"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/components"
	"github.com/cedmundo/gooi/layout"
)

const (
	fontPath = "resources/ADLaMDisplay-Regular.ttf"
	iconPath = "resources/happy-sharp.svg"
)

var labelPadding = layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8}
var buttonPadding = layout.Rect4i{Top: 10, Left: 16, Right: 16, Bottom: 10}
var textNormal = layout.Color{R: 220, G: 220, B: 220, A: 255}

func mustLabel(fonts *components.Fonts, text string, style components.Style) *layout.Box {
	label, err := components.Label(fonts, text, style)
	if err != nil {
		panic(err)
	}
	return label
}

func sectionHeading(fonts *components.Fonts, text string) *layout.Box {
	return mustLabel(fonts, text, components.Style{
		FontPath:  fontPath,
		FontSize:  20,
		TextColor: textNormal,
	})
}

func mustIconLabel(fonts *components.Fonts, icons *components.Icons, iconSize layout.Vec2i, text string, style components.Style) *layout.Box {
	box, err := components.IconLabel(fonts, icons, iconPath, iconSize, text, style)
	if err != nil {
		panic(err)
	}
	return box
}

func mustIconButton(fonts *components.Fonts, icons *components.Icons, queue *layout.EventQueue, iconSize layout.Vec2i, text string, style components.Style, onClick layout.Handler) *layout.Box {
	box, err := components.IconButton(fonts, icons, queue, iconPath, iconSize, text, style, onClick)
	if err != nil {
		panic(err)
	}
	return box
}

// makeUI builds the queue before the icon buttons, since IconButton
// registers its own hover/press/click handlers against it during
// construction - root is filled in with its real Children only after
// everything referencing it already holds a pointer to it, same pattern
// cmd/component-button-example uses.
func makeUI(fonts *components.Fonts, icons *components.Icons, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	counter := 0

	plainIconLabel := mustIconLabel(fonts, icons, layout.Vec2i{X: 28, Y: 28}, "No background", components.Style{
		FontPath:  fontPath,
		FontSize:  18,
		TextColor: textNormal,
	})

	pillIconLabel := mustIconLabel(fonts, icons, layout.Vec2i{X: 28, Y: 28}, "With background", components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  layout.Color{R: 245, G: 245, B: 250, A: 255},
		Background: layout.Color{R: 45, G: 45, B: 55, A: 255},
		Padding:    labelPadding,
	})

	counterLabel := mustLabel(fonts, "Clicked: 0", components.Style{
		FontPath:  fontPath,
		FontSize:  24,
		TextColor: textNormal,
		Padding:   labelPadding,
	})

	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 420, Y: 360},
		MaxSize: layout.Vec2i{X: 420, Y: 360},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:     10,
	}

	queue := layout.NewEventQueue(root)

	updateCounter := func() {
		counterLabel.Text = fmt.Sprintf("Clicked: %d", counter)
		root.MeasureLayout(ctx.TextEngine)
	}

	incrementStyle := components.Style{
		FontPath:          fontPath,
		FontSize:          18,
		TextColor:         layout.Color{R: 20, G: 35, B: 20, A: 255},
		Background:        layout.Color{R: 90, G: 200, B: 120, A: 255},
		HoverBackground:   layout.Color{R: 120, G: 220, B: 150, A: 255},
		PressedBackground: layout.Color{R: 60, G: 150, B: 90, A: 255},
		HoverTextColor:    layout.Color{R: 10, G: 25, B: 10, A: 255},
		PressedTextColor:  layout.Color{R: 230, G: 255, B: 230, A: 255},
		Padding:           buttonPadding,
	}
	incrementButton := mustIconButton(fonts, icons, queue, layout.Vec2i{X: 20, Y: 20}, "Increment", incrementStyle, func(target *layout.Box, event layout.PointerEvent) error {
		counter++
		updateCounter()
		return nil
	})
	incrementButton.MinSize = layout.Vec2i{X: 150, Y: 20}

	// resetButton is icon-only (text: "") - IconButton doesn't need any
	// special casing for this, an empty-text label sub-box just renders
	// nothing and takes no content size.
	resetStyle := components.Style{
		FontPath:          fontPath,
		FontSize:          18,
		Background:        layout.Color{R: 190, G: 70, B: 70, A: 255},
		HoverBackground:   layout.Color{R: 215, G: 95, B: 95, A: 255},
		PressedBackground: layout.Color{R: 150, G: 45, B: 45, A: 255},
		Padding:           buttonPadding,
	}
	resetButton := mustIconButton(fonts, icons, queue, layout.Vec2i{X: 24, Y: 24}, "", resetStyle, func(target *layout.Box, event layout.PointerEvent) error {
		counter = 0
		updateCounter()
		return nil
	})
	resetButton.MinSize = layout.Vec2i{X: 44, Y: 44}

	buttonsRow := &layout.Box{
		Name:       "buttons",
		Flow:       layout.FlowHorizontal,
		CrossAlign: layout.AlignCenter,
		Gap:        10,
		Children:   []*layout.Box{incrementButton, resetButton},
	}

	root.Children = []*layout.Box{
		sectionHeading(fonts, "IconLabel"),
		plainIconLabel,
		pillIconLabel,
		sectionHeading(fonts, "IconButton"),
		counterLabel,
		buttonsRow,
	}
	return root, queue
}

func main() {
	defer binsdl.Load().Unload()
	defer sdl.Quit()

	defer binttf.Load().Unload()
	defer binimg.Load().Unload()

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		panic(err)
	}

	if err := ttf.Init(); err != nil {
		panic(err)
	}
	defer ttf.Quit()

	fonts := components.NewFonts()
	defer fonts.Close()

	ctx, err := layout.NewGPUContext("Icon Examples", 420, 360)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	icons := components.NewIcons(ctx)
	defer icons.Close()

	ui, queue := makeUI(fonts, icons, ctx)
	defer ui.Destroy()
	ui.MeasureLayout(ctx.TextEngine)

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
			}

			if event.Type == sdl.EVENT_MOUSE_MOTION {
				motion := event.MouseMotionEvent()
				queue.HandlePointerMotion(layout.Vec2i{X: int(motion.X), Y: int(motion.Y)})
			}

			if event.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
				button := event.MouseButtonEvent()
				queue.HandlePointerDown(layout.Vec2i{X: int(button.X), Y: int(button.Y)})
			}

			if event.Type == sdl.EVENT_MOUSE_BUTTON_UP {
				button := event.MouseButtonEvent()
				queue.HandlePointerUp(layout.Vec2i{X: int(button.X), Y: int(button.Y)})
			}
		}
		queue.Dispatch()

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
