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

// makeUI builds the queue before Tabs, since it registers its own header
// click handlers against it during construction - root is filled in with
// its real Children only after everything referencing it already holds a
// pointer to it.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 360, Y: 240},
		MaxSize: layout.Vec2i{X: 360, Y: 240},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
	}

	queue := layout.NewEventQueue(root)

	headerStyle := components.Style{
		FontPath:         fontPath,
		FontSize:         16,
		TextColor:        layout.Color{R: 200, G: 200, B: 200, A: 255},
		Background:       layout.Color{R: 45, G: 45, B: 50, A: 255},
		ActiveBackground: layout.Color{R: 90, G: 200, B: 120, A: 255},
		ActiveTextColor:  layout.Color{R: 20, G: 35, B: 20, A: 255},
		Padding:          layout.Rect4i{Top: 8, Bottom: 8, Left: 14, Right: 14},
	}

	contentStyle := components.Style{
		FontPath:  fontPath,
		FontSize:  18,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   layout.Rect4i{Top: 12, Left: 4, Right: 4, Bottom: 4},
	}

	tabs := []components.Tab{
		{Value: "profile", Label: "Profile", Content: mustLabel(fonts, "Profile: Carlos", contentStyle)},
		{Value: "settings", Label: "Settings", Content: mustLabel(fonts, "Settings: dark theme", contentStyle)},
		{Value: "about", Label: "About", Content: mustLabel(fonts, "About: gooi demo", contentStyle)},
	}

	box, _, err := components.Tabs(fonts, queue, tabs, "profile", headerStyle, func(target *layout.Box, event layout.PointerEvent) error {
		root.MeasureLayout(ctx.TextEngine)
		return nil
	})
	if err != nil {
		panic(err)
	}

	root.Children = []*layout.Box{box}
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

	ctx, err := layout.NewGPUContext("Tabs Example", 360, 240)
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
