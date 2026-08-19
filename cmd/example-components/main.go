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

func makeUI(fonts *components.Fonts) *layout.Box {
	heading := components.Style{
		FontPath:  fontPath,
		FontSize:  34,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
	}
	body := components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  layout.Color{R: 200, G: 200, B: 200, A: 255},
		Background: layout.Color{R: 40, G: 40, B: 48, A: 255},
		Padding:    layout.Rect4i{Top: 8, Left: 8, Right: 8, Bottom: 8},
	}

	title, err := components.Label(fonts, "gooi components", heading)
	if err != nil {
		panic(err)
	}

	subtitle, err := components.Label(fonts, "Label is the first component built on the layout engine.", body)
	if err != nil {
		panic(err)
	}
	subtitle.Overflow = layout.OverflowWrap
	subtitle.CrossResize = layout.ResizeStretch

	return &layout.Box{
		Name:     "root",
		Color:    layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:     layout.FlowVertical,
		MinSize:  layout.Vec2i{X: 420, Y: 200},
		MaxSize:  layout.Vec2i{X: 420, Y: 200},
		Padding:  layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:      10,
		Children: []*layout.Box{title, subtitle},
	}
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

	ctx, err := layout.NewGPUContext("Components", 420, 200)
	if err != nil {
		panic(err)
	}
	defer ctx.Destroy()

	ui := makeUI(fonts)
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
