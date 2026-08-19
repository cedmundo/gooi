package main

import (
	"github.com/Zyko0/go-sdl3/bin/binimg"
	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/bin/binttf"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
	"github.com/cedmundo/gooi/components"
	"github.com/cedmundo/gooi/layout"
)

const fontPath = "resources/ADLaMDisplay-Regular.ttf"

var itemPadding = layout.Rect4i{Top: 6, Left: 10, Right: 10, Bottom: 6}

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

// makeUI builds the queue before the button/overlay, since they register
// their own handlers against it during construction - root is filled in
// with its real Children only after everything referencing it already
// holds a pointer to it. The trigger button is pinned near the bottom-right
// corner of the window (PositionAbsolute) so opening the overlay below it
// would run off-screen at the default down-right growth - exercising
// OpenAt's flip/clamp logic, not just the happy path.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	itemStyle := components.Style{
		FontPath:  fontPath,
		FontSize:  16,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   itemPadding,
	}
	overlayBox := &layout.Box{
		Name:    "overlay",
		Flow:    layout.FlowVertical,
		Color:   layout.Color{R: 55, G: 55, B: 60, A: 255},
		Padding: layout.Rect4i{Top: 6, Bottom: 6, Left: 4, Right: 4},
		Gap:     2,
		Children: []*layout.Box{
			mustLabel(fonts, "Item A", itemStyle),
			mustLabel(fonts, "Item B", itemStyle),
			mustLabel(fonts, "Item C", itemStyle),
		},
	}

	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		MinSize: layout.Vec2i{X: 360, Y: 240},
		MaxSize: layout.Vec2i{X: 360, Y: 240},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
	}

	queue := layout.NewEventQueue(root)
	overlay := components.NewOverlay(root, queue, overlayBox, 100)

	buttonStyle := components.Style{
		FontPath:          fontPath,
		FontSize:          16,
		TextColor:         layout.Color{R: 20, G: 35, B: 20, A: 255},
		Background:        layout.Color{R: 90, G: 200, B: 120, A: 255},
		HoverBackground:   layout.Color{R: 120, G: 220, B: 150, A: 255},
		PressedBackground: layout.Color{R: 60, G: 150, B: 90, A: 255},
		Padding:           layout.Rect4i{Top: 8, Bottom: 8, Left: 14, Right: 14},
	}

	var trigger *layout.Box
	trigger = mustButton(fonts, queue, "Options", buttonStyle, func(target *layout.Box, event layout.PointerEvent) error {
		if overlay.Open {
			overlay.Close()
		} else {
			near, far := components.AnchorBelow(trigger)
			overlay.OpenAt(ctx.TextEngine, near, far)
		}
		return nil
	})
	trigger.PositionMode = layout.PositionAbsolute
	trigger.AnchorX = layout.AlignEnd
	trigger.AnchorY = layout.AlignEnd

	overlay.CloseOnOutsideClick(trigger)

	root.Children = []*layout.Box{trigger}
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

	ctx, err := layout.NewGPUContext("Overlay Example", 360, 240)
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
