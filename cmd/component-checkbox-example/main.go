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

var rowPadding = layout.Rect4i{Top: 6, Left: 6, Right: 6, Bottom: 6}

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

func mustCheckbox(fonts *components.Fonts, queue *layout.EventQueue, text string, style components.Style, initial bool, onChange layout.Handler) (*layout.Box, *components.CheckboxState) {
	box, state, err := components.Checkbox(fonts, queue, text, style, initial, onChange)
	if err != nil {
		panic(err)
	}
	return box, state
}

func mustRadioButton(group *components.RadioGroup, fonts *components.Fonts, text, value string, style components.Style, onChange layout.Handler) *layout.Box {
	box, err := group.RadioButton(fonts, text, value, style, onChange)
	if err != nil {
		panic(err)
	}
	return box
}

// makeUI builds the queue before the checkbox/radios, since they register
// their own click handlers against it during construction - root is filled
// in with its real Children only after everything referencing it (the
// queue, the closures) already holds a pointer to it.
func makeUI(fonts *components.Fonts, ctx *layout.GPUContext) (*layout.Box, *layout.EventQueue) {
	statusLabel := mustLabel(fonts, "Checked: false | Selected: red", components.Style{
		FontPath:  fontPath,
		FontSize:  20,
		TextColor: layout.Color{R: 230, G: 230, B: 230, A: 255},
		Padding:   rowPadding,
	})

	root := &layout.Box{
		Name:    "root",
		Color:   layout.Color{R: 30, G: 30, B: 30, A: 255},
		Flow:    layout.FlowVertical,
		MinSize: layout.Vec2i{X: 360, Y: 220},
		MaxSize: layout.Vec2i{X: 360, Y: 220},
		Padding: layout.Rect4i{Top: 10, Bottom: 10, Left: 10, Right: 10},
		Gap:     10,
	}

	queue := layout.NewEventQueue(root)

	checkedText := "false"
	selectedText := "red"
	updateStatus := func() {
		statusLabel.Text = fmt.Sprintf("Checked: %s | Selected: %s", checkedText, selectedText)
		root.MeasureLayout(ctx.TextEngine)
	}

	toggleStyle := components.Style{
		FontPath:   fontPath,
		FontSize:   18,
		TextColor:  layout.Color{R: 230, G: 230, B: 230, A: 255},
		Background: layout.Color{R: 30, G: 30, B: 30, A: 255},
		CheckColor: layout.Color{R: 90, G: 200, B: 120, A: 255},
		Padding:    rowPadding,
	}

	var checkboxState *components.CheckboxState
	checkboxBox, checkboxState := mustCheckbox(fonts, queue, "Subscribe", toggleStyle, false, func(target *layout.Box, event layout.PointerEvent) error {
		checkedText = fmt.Sprintf("%t", checkboxState.Checked)
		updateStatus()
		return nil
	})

	group := components.NewRadioGroup(queue, "red")
	onRadioChange := func(target *layout.Box, event layout.PointerEvent) error {
		selectedText = group.Selected
		updateStatus()
		return nil
	}
	redRadio := mustRadioButton(group, fonts, "Red", "red", toggleStyle, onRadioChange)
	greenRadio := mustRadioButton(group, fonts, "Green", "green", toggleStyle, onRadioChange)
	blueRadio := mustRadioButton(group, fonts, "Blue", "blue", toggleStyle, onRadioChange)

	radiosRow := &layout.Box{
		Name:     "radios",
		Flow:     layout.FlowHorizontal,
		Gap:      16,
		Children: []*layout.Box{redRadio, greenRadio, blueRadio},
	}

	root.Children = []*layout.Box{statusLabel, checkboxBox, radiosRow}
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

	ctx, err := layout.NewGPUContext("Checkbox/RadioGroup Examples", 360, 220)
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
