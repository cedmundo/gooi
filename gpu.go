package main

import (
	_ "embed"
	"errors"
	"unsafe"

	"github.com/Zyko0/go-sdl3/img"
	"github.com/Zyko0/go-sdl3/sdl"
)

//go:embed shaders/compiled/spirv/quad.vert.spv
var quadVertSPV []byte

//go:embed shaders/compiled/spirv/box.frag.spv
var boxFragSPV []byte

//go:embed shaders/compiled/spirv/tex.frag.spv
var texFragSPV []byte

// quadVertexUniform mirrors quad.vert.hlsl's cbuffer exactly: two float4-sized
// slots, so there's no HLSL cbuffer packing rule to get wrong by hand.
type quadVertexUniform struct {
	RectX, RectY, RectW, RectH     float32
	ScreenW, ScreenH, _pad0, _pad1 float32
}

// colorUniform mirrors box.frag.hlsl's cbuffer.
type colorUniform struct {
	R, G, B, A float32
}

// uniformBytes views v's bytes for PushVertexUniformData/PushFragmentUniformData,
// which both take a plain []byte - same pattern the go-sdl3 GPU examples use.
func uniformBytes[T any](v *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(v)), unsafe.Sizeof(*v))
}

// GPUContext owns every GPU resource that isn't specific to a single Box:
// the device, window, the two pipelines this project needs (flat-fill boxes,
// textured images), and the sampler images are drawn with.
type GPUContext struct {
	Device        *sdl.GPUDevice
	Window        *sdl.Window
	BoxPipeline   *sdl.GPUGraphicsPipeline
	ImagePipeline *sdl.GPUGraphicsPipeline
	Sampler       *sdl.GPUSampler
}

func loadShader(device *sdl.GPUDevice, code []byte, stage sdl.GPUShaderStage, numSamplers, numUniformBuffers uint32) (*sdl.GPUShader, error) {
	return device.CreateGPUShader(&sdl.GPUShaderCreateInfo{
		Code:              code,
		Entrypoint:        "main",
		Format:            sdl.GPU_SHADERFORMAT_SPIRV,
		Stage:             stage,
		NumSamplers:       numSamplers,
		NumUniformBuffers: numUniformBuffers,
	})
}

// NewGPUContext creates the GPU device, claims a window for it, and builds
// the box/image pipelines. Only SPIR-V is targeted for now - this is a
// prototype for a future C/GPU port, being developed and tested against this
// machine's Vulkan backend; other backends are a follow-up.
func NewGPUContext(title string, w, h int) (*GPUContext, error) {
	device, err := sdl.CreateGPUDevice(sdl.GPU_SHADERFORMAT_SPIRV, true, "")
	if err != nil {
		return nil, errors.New("failed to create gpu device: " + err.Error())
	}

	window, err := sdl.CreateWindow(title, w, h, sdl.WINDOW_RESIZABLE)
	if err != nil {
		return nil, errors.New("failed to create window: " + err.Error())
	}

	if err := device.ClaimWindow(window); err != nil {
		return nil, errors.New("failed to claim window for gpu device: " + err.Error())
	}

	vert, err := loadShader(device, quadVertSPV, sdl.GPU_SHADERSTAGE_VERTEX, 0, 1)
	if err != nil {
		return nil, errors.New("failed to create quad vertex shader: " + err.Error())
	}
	boxFrag, err := loadShader(device, boxFragSPV, sdl.GPU_SHADERSTAGE_FRAGMENT, 0, 1)
	if err != nil {
		return nil, errors.New("failed to create box fragment shader: " + err.Error())
	}
	texFrag, err := loadShader(device, texFragSPV, sdl.GPU_SHADERSTAGE_FRAGMENT, 1, 0)
	if err != nil {
		return nil, errors.New("failed to create tex fragment shader: " + err.Error())
	}

	// alpha blending, same as the SetBlendMode(BLENDMODE_BLEND) fix from
	// earlier - configured once per pipeline instead of once per texture.
	colorTarget := sdl.GPUColorTargetDescription{
		Format: device.SwapchainTextureFormat(window),
		BlendState: sdl.GPUColorTargetBlendState{
			EnableBlend:         true,
			SrcColorBlendfactor: sdl.GPU_BLENDFACTOR_SRC_ALPHA,
			DstColorBlendfactor: sdl.GPU_BLENDFACTOR_ONE_MINUS_SRC_ALPHA,
			ColorBlendOp:        sdl.GPU_BLENDOP_ADD,
			SrcAlphaBlendfactor: sdl.GPU_BLENDFACTOR_SRC_ALPHA,
			DstAlphaBlendfactor: sdl.GPU_BLENDFACTOR_ONE_MINUS_SRC_ALPHA,
			AlphaBlendOp:        sdl.GPU_BLENDOP_ADD,
		},
	}
	targetInfo := sdl.GPUGraphicsPipelineTargetInfo{
		ColorTargetDescriptions: []sdl.GPUColorTargetDescription{colorTarget},
	}

	boxPipeline, err := device.CreateGraphicsPipeline(&sdl.GPUGraphicsPipelineCreateInfo{
		VertexShader:   vert,
		FragmentShader: boxFrag,
		PrimitiveType:  sdl.GPU_PRIMITIVETYPE_TRIANGLELIST,
		TargetInfo:     targetInfo,
	})
	if err != nil {
		return nil, errors.New("failed to create box pipeline: " + err.Error())
	}

	imagePipeline, err := device.CreateGraphicsPipeline(&sdl.GPUGraphicsPipelineCreateInfo{
		VertexShader:   vert,
		FragmentShader: texFrag,
		PrimitiveType:  sdl.GPU_PRIMITIVETYPE_TRIANGLELIST,
		TargetInfo:     targetInfo,
	})
	if err != nil {
		return nil, errors.New("failed to create image pipeline: " + err.Error())
	}

	device.ReleaseShader(vert)
	device.ReleaseShader(boxFrag)
	device.ReleaseShader(texFrag)

	sampler, err := device.CreateSampler(&sdl.GPUSamplerCreateInfo{
		MinFilter:    sdl.GPU_FILTER_LINEAR,
		MagFilter:    sdl.GPU_FILTER_LINEAR,
		MipmapMode:   sdl.GPU_SAMPLERMIPMAPMODE_LINEAR,
		AddressModeU: sdl.GPU_SAMPLERADDRESSMODE_CLAMP_TO_EDGE,
		AddressModeV: sdl.GPU_SAMPLERADDRESSMODE_CLAMP_TO_EDGE,
		AddressModeW: sdl.GPU_SAMPLERADDRESSMODE_CLAMP_TO_EDGE,
	})
	if err != nil {
		return nil, errors.New("failed to create sampler: " + err.Error())
	}

	return &GPUContext{
		Device:        device,
		Window:        window,
		BoxPipeline:   boxPipeline,
		ImagePipeline: imagePipeline,
		Sampler:       sampler,
	}, nil
}

func (ctx *GPUContext) Destroy() {
	ctx.Device.ReleaseSampler(ctx.Sampler)
	ctx.Device.ReleaseGraphicsPipeline(ctx.BoxPipeline)
	ctx.Device.ReleaseGraphicsPipeline(ctx.ImagePipeline)
	ctx.Device.ReleaseWindow(ctx.Window)
	ctx.Window.Destroy()
	ctx.Device.Destroy()
}

// LoadGPUImage decodes an image file to a GPU texture. img.LoadTexture can't
// be used here - it requires an *sdl.Renderer, which this project no longer
// creates - so this decodes to a surface (img.Load), converts it to a known
// tightly-describable pixel format, and uploads it manually via a transfer
// buffer + copy pass, the same sequence SDL_GPU's own examples use.
func LoadGPUImage(ctx *GPUContext, path string) (*sdl.GPUTexture, Vec2i, error) {
	surface, err := img.Load(path)
	if err != nil {
		return nil, Vec2i{}, errors.New("failed to load image: " + err.Error())
	}
	defer surface.Destroy()

	if surface.Format != sdl.PIXELFORMAT_RGBA32 {
		converted, err := surface.Convert(sdl.PIXELFORMAT_RGBA32)
		if err != nil {
			return nil, Vec2i{}, errors.New("failed to convert image to RGBA32: " + err.Error())
		}
		surface.Destroy()
		surface = converted
	}

	device := ctx.Device
	w, h := uint32(surface.W), uint32(surface.H)

	texture, err := device.CreateTexture(&sdl.GPUTextureCreateInfo{
		Type:              sdl.GPU_TEXTURETYPE_2D,
		Format:            sdl.GPU_TEXTUREFORMAT_R8G8B8A8_UNORM,
		Width:             w,
		Height:            h,
		LayerCountOrDepth: 1,
		NumLevels:         1,
		Usage:             sdl.GPU_TEXTUREUSAGE_SAMPLER,
	})
	if err != nil {
		return nil, Vec2i{}, errors.New("failed to create texture: " + err.Error())
	}

	pixels := surface.Pixels()
	transfer, err := device.CreateTransferBuffer(&sdl.GPUTransferBufferCreateInfo{
		Usage: sdl.GPU_TRANSFERBUFFERUSAGE_UPLOAD,
		Size:  uint32(len(pixels)),
	})
	if err != nil {
		return nil, Vec2i{}, errors.New("failed to create transfer buffer: " + err.Error())
	}

	ptr, err := device.MapTransferBuffer(transfer, false)
	if err != nil {
		return nil, Vec2i{}, errors.New("failed to map transfer buffer: " + err.Error())
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(pixels)), pixels)
	device.UnmapTransferBuffer(transfer)

	cmdbuf, err := device.AcquireCommandBuffer()
	if err != nil {
		return nil, Vec2i{}, errors.New("failed to acquire command buffer: " + err.Error())
	}
	copyPass := cmdbuf.BeginCopyPass()
	copyPass.UploadToGPUTexture(
		&sdl.GPUTextureTransferInfo{
			TransferBuffer: transfer,
			PixelsPerRow:   uint32(surface.Pitch / 4),
			RowsPerLayer:   h,
		},
		&sdl.GPUTextureRegion{Texture: texture, W: w, H: h, D: 1},
		false,
	)
	copyPass.End()
	if err := cmdbuf.Submit(); err != nil {
		return nil, Vec2i{}, errors.New("failed to submit texture upload: " + err.Error())
	}

	device.ReleaseTransferBuffer(transfer)

	return texture, Vec2i{X: int(w), Y: int(h)}, nil
}

// pushQuadUniform pushes the position/size/screen uniform quad.vert.hlsl reads
// to place its generated unit quad in NDC - shared by every box/image draw.
func pushQuadUniform(cmdbuf *sdl.GPUCommandBuffer, x, y, w, h float32, screen Vec2i) {
	u := quadVertexUniform{
		RectX: x, RectY: y, RectW: w, RectH: h,
		ScreenW: float32(screen.X), ScreenH: float32(screen.Y),
	}
	cmdbuf.PushVertexUniformData(0, uniformBytes(&u))
}

// drawBox draws this box's flat background fill. TODO: still a solid rect,
// no rounded corners/gradients/borders - that's the box-styling work this
// whole GPU port exists to make feasible, once this pipeline is proven.
func (b *Box) drawBox(cmdbuf *sdl.GPUCommandBuffer, pass *sdl.GPURenderPass, ctx *GPUContext, screen Vec2i) {
	if b.Color.A == 0 {
		return // fully transparent - no-op, same visual result as drawing it
	}

	pass.BindGraphicsPipeline(ctx.BoxPipeline)
	pushQuadUniform(cmdbuf, float32(b.Position.X), float32(b.Position.Y), float32(b.Size.X), float32(b.Size.Y), screen)

	color := colorUniform{
		R: float32(b.Color.R) / 255,
		G: float32(b.Color.G) / 255,
		B: float32(b.Color.B) / 255,
		A: float32(b.Color.A) / 255,
	}
	cmdbuf.PushFragmentUniformData(0, uniformBytes(&color))

	pass.DrawPrimitives(6, 1, 0, 0)
}

// drawImage draws this box's GPUTexture scaled to fill its content box
// (Size minus Padding) - replaces RenderTexture's plain-image branch.
func (b *Box) drawImage(cmdbuf *sdl.GPUCommandBuffer, pass *sdl.GPURenderPass, ctx *GPUContext, screen Vec2i) {
	x := float32(b.Position.X + b.Padding.Left)
	y := float32(b.Position.Y + b.Padding.Top)
	w := float32(b.Size.X - b.Padding.Left - b.Padding.Right)
	h := float32(b.Size.Y - b.Padding.Top - b.Padding.Bottom)

	pass.BindGraphicsPipeline(ctx.ImagePipeline)
	pass.BindFragmentSamplers([]sdl.GPUTextureSamplerBinding{
		{Texture: b.GPUTexture, Sampler: ctx.Sampler},
	})
	pushQuadUniform(cmdbuf, x, y, w, h, screen)
	pass.DrawPrimitives(6, 1, 0, 0)
}

// Render walks the box tree, drawing each box's background and (if present)
// its image on top, then recurses into children with the scissor rect
// narrowed to this box's bounds - same clip-then-recurse-then-restore shape
// the old SDL_Renderer Render used, just SetScissor instead of SetClipRect.
func (b *Box) Render(ctx *GPUContext, cmdbuf *sdl.GPUCommandBuffer, pass *sdl.GPURenderPass, screen Vec2i, parent *Box) {
	b.drawBox(cmdbuf, pass, ctx, screen)
	if b.GPUTexture != nil {
		b.drawImage(cmdbuf, pass, ctx, screen)
	}

	for _, child := range b.Children {
		pass.SetScissor(&sdl.Rect{
			X: int32(b.Position.X), Y: int32(b.Position.Y),
			W: int32(b.Size.X), H: int32(b.Size.Y),
		})
		child.Render(ctx, cmdbuf, pass, screen, b)
	}

	if parent != nil {
		pass.SetScissor(&sdl.Rect{
			X: int32(parent.Position.X), Y: int32(parent.Position.Y),
			W: int32(parent.Size.X), H: int32(parent.Size.Y),
		})
	}
}
