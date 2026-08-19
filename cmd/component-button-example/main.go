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

const fontPath = "resources/ADLaMDisplay-Regular.ttf"

var labelPadding = layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8}
var buttonPadding = layout.Rect4i{Top: 10, Left: 18, Right: 18, Bottom: 10}

// mustLabel panics on error instead of returning it - fine for a demo's
// static UI construction, where a failure (a bad font path) means the demo
// itself is broken, not something to recover from at runtime.
func mustLabel(fonts *components.Fonts, text string, style components.Style) *layout.Box {
	label, err := components.Label(fonts, text, style)
	if err != nil {
		panic(err)
	}
	return label
}

func mustButton(fonts *components.Fonts, queue *layout.EventQueue, text string, style components.Style, onClick layout.Handler) *layout.Box {
	button, err := components.Button(fonts, queue, text, style, onClick)
	if err != nil {
		panic(err)
	}
	return button
}

// makeUI builds the queue before the buttons, since Button registers its
// own hover/press/click handlers against it during construction - root is
// filled in with its real Children only after everything referencing it
// (the queue, the buttons' closures) already holds a pointer to it.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	counter := 0

	counterLabel := mustLabel(fonts, "Clicked: 0", components.Style{
		FontPath:  fontPath,
		FontSize:  24,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   labelPadding,
	})

	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 380, Y: 200},
		MaxSize: layout.Vec2i{X: 380, Y: 200},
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
	incrementButton := mustButton(fonts, queue, "Increment", incrementStyle, func(target *layout.Box, event layout.PointerEvent) error {
		counter++
		updateCounter()
		return nil
	})
	incrementButton.MinSize = layout.Vec2i{X: 130, Y: 20}

	resetStyle := components.Style{
		FontPath:          fontPath,
		FontSize:          18,
		TextColor:         layout.Color{R: 250, G: 235, B: 235, A: 255},
		Background:        layout.Color{R: 190, G: 70, B: 70, A: 255},
		HoverBackground:   layout.Color{R: 215, G: 95, B: 95, A: 255},
		PressedBackground: layout.Color{R: 150, G: 45, B: 45, A: 255},
		HoverTextColor:    layout.Color{R: 255, G: 255, B: 255, A: 255},
		PressedTextColor:  layout.Color{R: 255, G: 220, B: 220, A: 255},
		Padding:           buttonPadding,
	}
	resetButton := mustButton(fonts, queue, "Reset", resetStyle, func(target *layout.Box, event layout.PointerEvent) error {
		counter = 0
		updateCounter()
		return nil
	})
	resetButton.MinSize = layout.Vec2i{X: 130, Y: 20}

	buttonsRow := &layout.Box{
		Name:     "buttons",
		Flow:     layout.FlowHorizontal,
		Gap:      10,
		Children: []*layout.Box{incrementButton, resetButton},
	}

	root.Children = []*layout.Box{counterLabel, buttonsRow}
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

	ctx, err := layout.NewGPUContext("Button Examples", 380, 200)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	ui, queue := makeUI(fonts, ctx)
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
