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

// makeUI builds the queue before ContextMenu, since it registers its own
// handlers against it during construction - root is filled in with its
// real Children only after everything referencing it already holds a
// pointer to it. The menu is anchored on root itself ("right-click
// anywhere"), so the trigger point is wherever the user actually
// right-clicks - AtPoint, not AnchorBelow.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	statusLabel := mustLabel(fonts, "Right-click anywhere", components.Style{
		FontPath:  fontPath,
		FontSize:  20,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   layout.Rect4i{Top: 6, Left: 6, Right: 6, Bottom: 6},
	})

	root := &layout.Box{
		Name:     "root",
		Color:    layout.Color{R: 30, G: 30, B: 30, A: 255},
		MinSize:  layout.Vec2i{X: 360, Y: 240},
		MaxSize:  layout.Vec2i{X: 360, Y: 240},
		Padding:  layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Children: []*layout.Box{statusLabel},
	}

	queue := layout.NewEventQueue(root)

	itemStyle := components.Style{
		FontPath:          fontPath,
		FontSize:          16,
		TextColor:         layout.Color{R: 230, G: 230, B: 230, A: 255},
		Background:        layout.Color{R: 55, G: 55, B: 60, A: 255},
		HoverBackground:   layout.Color{R: 75, G: 75, B: 82, A: 255},
		PressedBackground: layout.Color{R: 45, G: 45, B: 50, A: 255},
		Padding:           layout.Rect4i{Top: 6, Bottom: 6, Left: 10, Right: 10},
	}

	items := []components.MenuItem{
		{Label: "Reload", OnClick: func(target *layout.Box, event layout.PointerEvent) error {
			statusLabel.Text = "Reloaded"
			root.MeasureLayout(ctx.TextEngine)
			return nil
		}},
		{Label: "Copy", OnClick: func(target *layout.Box, event layout.PointerEvent) error {
			statusLabel.Text = "Copied"
			root.MeasureLayout(ctx.TextEngine)
			return nil
		}},
		{Label: "About", OnClick: func(target *layout.Box, event layout.PointerEvent) error {
			statusLabel.Text = "gooi demo"
			root.MeasureLayout(ctx.TextEngine)
			return nil
		}},
	}

	if _, err := components.ContextMenu(fonts, queue, root, root, ctx.TextEngine, itemStyle, items); err != nil {
		panic(err)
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

	ctx, err := layout.NewGPUContext("ContextMenu Example", 360, 240)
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
				pt := layout.Vec2i{X: int(button.X), Y: int(button.Y)}
				queue.HandlePointerDown(pt)
				if sdl.MouseButtonFlags(button.Button) == sdl.BUTTON_RIGHT {
					queue.HandleContextMenu(pt)
				}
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
