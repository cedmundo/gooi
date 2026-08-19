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

var labelPadding = layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8}

var (
	textNormal  = layout.Color{R: 220, G: 220, B: 220, A: 255}
	textAccent  = layout.Color{R: 230, G: 170, B: 70, A: 255}
	textOnPanel = layout.Color{R: 245, G: 245, B: 250, A: 255}
	bgPanel     = layout.Color{R: 45, G: 45, B: 55, A: 255}
	bgAccent    = layout.Color{R: 90, G: 60, B: 140, A: 255}

	// hoverNormalStyle is both what the "hover me" label starts as and what
	// the EventQueue-driven handlers below revert to on HoverLeave.
	hoverNormalStyle = components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  textNormal,
		Background: bgPanel,
		Padding:    labelPadding,
	}
	hoverActiveTextColor  = layout.Color{R: 255, G: 255, B: 255, A: 255}
	hoverActiveBackground = layout.Color{R: 70, G: 110, B: 170, A: 255}
)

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

func sectionHeading(fonts *components.Fonts, text string) *layout.Box {
	return mustLabel(fonts, text, components.Style{
		FontPath:  fontPath,
		FontSize:  20,
		TextColor: textNormal,
	})
}

func makeUI(fonts *components.Fonts) (root, hoverLabel *layout.Box) {
	title := mustLabel(fonts, "Label examples", components.Style{
		FontPath:  fontPath,
		FontSize:  34,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   labelPadding,
	})

	noBackground := mustLabel(fonts, "No background", components.Style{
		FontPath:  fontPath,
		FontSize:  18,
		TextColor: textNormal,
		Padding:   labelPadding,
	})

	withBackground := mustLabel(fonts, "With background", components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  textNormal,
		Background: bgPanel,
		Padding:    labelPadding,
	})

	differentTextColor := mustLabel(fonts, "Different text color", components.Style{
		FontPath:  fontPath,
		FontSize:  18,
		TextColor: textAccent,
		Padding:   labelPadding,
	})

	differentTextAndBackground := mustLabel(fonts, "Different text & background", components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  textOnPanel,
		Background: bgAccent,
		Padding:    labelPadding,
	})

	hoverLabel = mustLabel(fonts, "Hover me", hoverNormalStyle)

	size14 := mustLabel(fonts, "Size 14", components.Style{FontPath: fontPath, FontSize: 14, TextColor: textNormal, Padding: labelPadding})
	size18 := mustLabel(fonts, "Size 18", components.Style{FontPath: fontPath, FontSize: 18, TextColor: textNormal, Padding: labelPadding})
	size24 := mustLabel(fonts, "Size 24", components.Style{FontPath: fontPath, FontSize: 24, TextColor: textNormal, Padding: labelPadding})
	size34 := mustLabel(fonts, "Size 34", components.Style{FontPath: fontPath, FontSize: 34, TextColor: textNormal, Padding: labelPadding})

	root = &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 460, Y: 700},
		MaxSize: layout.Vec2i{X: 460, Y: 700},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:     10,
		Children: []*layout.Box{
			title,
			sectionHeading(fonts, "Colors"),
			noBackground,
			withBackground,
			differentTextColor,
			differentTextAndBackground,
			hoverLabel,
			sectionHeading(fonts, "Sizes"),
			size14,
			size18,
			size24,
			size34,
		},
	}
	return root, hoverLabel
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

	ctx, err := layout.NewGPUContext("Label Examples", 460, 700)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	ui, hoverLabel := makeUI(fonts)
	defer ui.Destroy()
	ui.MeasureLayout(ctx.TextEngine)

	queue := layout.NewEventQueue(ui)
	queue.Register(hoverLabel, layout.EventHoverEnter, func(target *layout.Box, event layout.PointerEvent) error {
		target.TextColor = hoverActiveTextColor
		target.Color = hoverActiveBackground
		return nil
	})
	queue.Register(hoverLabel, layout.EventHoverLeave, func(target *layout.Box, event layout.PointerEvent) error {
		target.TextColor = hoverNormalStyle.TextColor
		target.Color = hoverNormalStyle.Background
		return nil
	})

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
