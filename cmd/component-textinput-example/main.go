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

// toKey translates the handful of control keys TextInput cares about from
// SDL's keycode space into the engine's own SDL-free layout.Key enum - the
// engine deliberately doesn't know about sdl.Keycode at all (see
// layout.Key's doc comment), so this translation always lives at the app
// level. Anything not in this switch (letters, digits, punctuation) is
// ignored here - those arrive via EVENT_TEXT_INPUT instead.
func toKey(k sdl.Keycode) (layout.Key, bool) {
	switch k {
	case sdl.K_BACKSPACE:
		return layout.KeyBackspace, true
	case sdl.K_DELETE:
		return layout.KeyDelete, true
	case sdl.K_LEFT:
		return layout.KeyLeft, true
	case sdl.K_RIGHT:
		return layout.KeyRight, true
	case sdl.K_HOME:
		return layout.KeyHome, true
	case sdl.K_END:
		return layout.KeyEnd, true
	case sdl.K_RETURN:
		return layout.KeyEnter, true
	case sdl.K_ESCAPE:
		return layout.KeyEscape, true
	}
	return 0, false
}

// makeUI builds the queue before the TextInput, since it registers its
// own handlers against it during construction - root is filled in with
// its real Children only after everything referencing it already holds a
// pointer to it.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	statusLabel := mustLabel(fonts, "Value: hello", components.Style{
		FontPath:  fontPath,
		FontSize:  20,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   layout.Rect4i{Top: 6, Left: 6, Right: 6, Bottom: 6},
	})

	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 360, Y: 200},
		MaxSize: layout.Vec2i{X: 360, Y: 200},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:     10,
	}

	queue := layout.NewEventQueue(root)

	inputStyle := components.Style{
		FontPath:        fontPath,
		FontSize:        18,
		TextColor:       layout.Color{R: 230, G: 230, B: 230, A: 255},
		Background:      layout.Color{R: 55, G: 55, B: 60, A: 255},
		FocusBackground: layout.Color{R: 70, G: 70, B: 90, A: 255},
		FocusTextColor:  layout.Color{R: 255, G: 255, B: 255, A: 255},
		Padding:         layout.Rect4i{Top: 8, Bottom: 8, Left: 10, Right: 10},
	}

	var inputBox *layout.Box
	var state *components.TextInputState
	var err error
	inputBox, state, err = components.TextInput(fonts, queue, root, ctx.TextEngine, ctx.Window, "hello", inputStyle, func(target *layout.Box, event layout.PointerEvent) error {
		statusLabel.Text = fmt.Sprintf("Value: %s", state.Value)
		root.MeasureLayout(ctx.TextEngine)
		return nil
	})
	if err != nil {
		panic(err)
	}

	root.Children = []*layout.Box{statusLabel, inputBox}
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

	ctx, err := layout.NewGPUContext("TextInput Example", 360, 200)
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

			if event.Type == sdl.EVENT_TEXT_INPUT {
				queue.HandleTextInput(event.TextInputEvent().Text)
			}

			if event.Type == sdl.EVENT_KEY_DOWN {
				if key, ok := toKey(event.KeyboardEvent().Key); ok {
					queue.HandleKeyDown(key)
				}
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
