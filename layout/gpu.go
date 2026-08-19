package layout

import (
	_ "embed"
	"errors"
	"unsafe"

	"github.com/Zyko0/go-sdl3/img"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

//go:embed shaders/compiled/spirv/quad.vert.spv
var quadVertSPV []byte

//go:embed shaders/compiled/spirv/box.frag.spv
var boxFragSPV []byte

//go:embed shaders/compiled/spirv/tex.frag.spv
var texFragSPV []byte

//go:embed shaders/compiled/spirv/text.vert.spv
var textVertSPV []byte

//go:embed shaders/compiled/spirv/text.frag.spv
var textFragSPV []byte

// quadVertexUniform mirrors quad.vert.hlsl's cbuffer exactly: two float4-sized
// slots, so there's no HLSL cbuffer packing rule to get wrong by hand.
type quadVertexUniform struct {
	RectX, RectY, RectW, RectH     float32
	ScreenW, ScreenH, _pad0, _pad1 float32
}

// colorUniform mirrors box.frag.hlsl's (and text.frag.hlsl's) cbuffer.
type colorUniform struct {
	R, G, B, A float32
}

// screenUniform mirrors text.vert.hlsl's cbuffer.
type screenUniform struct {
	ScreenW, ScreenH, _pad0, _pad1 float32
}

// textVertex is the interleaved {position, texcoord} layout text.vert.hlsl's
// vertex input state describes - built CPU-side from the separate XY/UV
// arrays a TTF_GPUAtlasDrawSequence provides.
type textVertex struct {
	X, Y, U, V float32
}

// uniformBytes views v's bytes for PushVertexUniformData/PushFragmentUniformData,
// which both take a plain []byte - same pattern the go-sdl3 GPU examples use.
func uniformBytes[T any](v *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(v)), unsafe.Sizeof(*v))
}

// GPUContext owns every GPU resource that isn't specific to a single Box:
// the device, window, the three pipelines this project needs (flat-fill
// boxes, textured images, text glyphs), the GPU text engine, and the
// sampler images/text are drawn with.
type GPUContext struct {
	Device        *sdl.GPUDevice
	Window        *sdl.Window
	BoxPipeline   *sdl.GPUGraphicsPipeline
	ImagePipeline *sdl.GPUGraphicsPipeline
	TextPipeline  *sdl.GPUGraphicsPipeline
	TextEngine    *ttf.TextEngine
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
	textVert, err := loadShader(device, textVertSPV, sdl.GPU_SHADERSTAGE_VERTEX, 0, 1)
	if err != nil {
		return nil, errors.New("failed to create text vertex shader: " + err.Error())
	}
	textFrag, err := loadShader(device, textFragSPV, sdl.GPU_SHADERSTAGE_FRAGMENT, 1, 1)
	if err != nil {
		return nil, errors.New("failed to create text fragment shader: " + err.Error())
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

	// text glyph geometry is data-driven (per-run vertex/index buffers from
	// TTF_GetGPUTextDrawData), unlike box/image's generated unit quad, so this
	// pipeline needs a real vertex input state. Unlike image drawing, text
	// needs its own fragment shader (text.frag.hlsl, not tex.frag.hlsl) to
	// tint the sampled glyph atlas by Box.TextColor - see drawText.
	textPipeline, err := device.CreateGraphicsPipeline(&sdl.GPUGraphicsPipelineCreateInfo{
		VertexShader:   textVert,
		FragmentShader: textFrag,
		PrimitiveType:  sdl.GPU_PRIMITIVETYPE_TRIANGLELIST,
		VertexInputState: sdl.GPUVertexInputState{
			VertexBufferDescriptions: []sdl.GPUVertexBufferDescription{
				{Slot: 0, InputRate: sdl.GPU_VERTEXINPUTRATE_VERTEX, Pitch: uint32(unsafe.Sizeof(textVertex{}))},
			},
			VertexAttributes: []sdl.GPUVertexAttribute{
				{BufferSlot: 0, Location: 0, Format: sdl.GPU_VERTEXELEMENTFORMAT_FLOAT2, Offset: 0},
				{BufferSlot: 0, Location: 1, Format: sdl.GPU_VERTEXELEMENTFORMAT_FLOAT2, Offset: 8},
			},
		},
		TargetInfo: targetInfo,
	})
	if err != nil {
		return nil, errors.New("failed to create text pipeline: " + err.Error())
	}

	device.ReleaseShader(vert)
	device.ReleaseShader(boxFrag)
	device.ReleaseShader(texFrag)
	device.ReleaseShader(textVert)
	device.ReleaseShader(textFrag)

	textEngine, err := ttf.CreateGPUTextEngine(device)
	if err != nil {
		return nil, errors.New("failed to create gpu text engine: " + err.Error())
	}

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
		TextPipeline:  textPipeline,
		TextEngine:    textEngine,
		Sampler:       sampler,
	}, nil
}

func (ctx *GPUContext) Destroy() {
	ctx.TextEngine.DestroyGPU()
	ctx.Device.ReleaseSampler(ctx.Sampler)
	ctx.Device.ReleaseGraphicsPipeline(ctx.BoxPipeline)
	ctx.Device.ReleaseGraphicsPipeline(ctx.ImagePipeline)
	ctx.Device.ReleaseGraphicsPipeline(ctx.TextPipeline)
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

// textDrawSequence is one prepared, GPU-uploaded draw call for a text box's
// glyphs - a text run can span multiple sequences (e.g. multiple atlas
// pages), so a box can have more than one. Rebuilt fresh every frame by
// prepareTextDraws - it does not persist across frames.
type textDrawSequence struct {
	VertexBuffer *sdl.GPUBuffer
	IndexBuffer  *sdl.GPUBuffer
	NumIndices   uint32
	Texture      *sdl.GPUTexture
}

// gpuResource is a buffer created for one frame's text draws, released after
// that frame's command buffer is submitted (safe per SDL_GPU's own examples,
// which release transfer buffers the same way - Release doesn't need to wait
// for in-flight GPU work referencing the resource to finish).
type gpuResource struct {
	Buffer   *sdl.GPUBuffer
	Transfer *sdl.GPUTransferBuffer
}

func (r gpuResource) Release(device *sdl.GPUDevice) {
	if r.Buffer != nil {
		device.ReleaseBuffer(r.Buffer)
	}
	if r.Transfer != nil {
		device.ReleaseTransferBuffer(r.Transfer)
	}
}

// uploadTextSequence uploads one TTF_GPUAtlasDrawSequence's glyph geometry
// into fresh GPU buffers via copyPass. TTF's vertex positions are local to
// the text run with +Y pointing up (per SDL_ttf's own doc comment on
// TTF_GetGPUTextDrawData); originX/originY place them at this box's actual
// on-screen position, flipping Y to this project's pixel-space-down
// convention (same flip quad.vert.hlsl does for generated quads).
func uploadTextSequence(device *sdl.GPUDevice, copyPass *sdl.GPUCopyPass, seq *ttf.GPUAtlasDrawSequence, originX, originY float32) (textDrawSequence, []gpuResource, bool) {
	numVerts := int(seq.NumVertices)
	numIndices := int(seq.NumIndices)
	if numVerts == 0 || numIndices == 0 {
		return textDrawSequence{}, nil, false
	}

	xy := unsafe.Slice(seq.Xy, numVerts)
	uv := unsafe.Slice(seq.Uv, numVerts)
	vertices := make([]textVertex, numVerts)
	for i := range vertices {
		vertices[i] = textVertex{
			X: originX + xy[i].X,
			Y: originY - xy[i].Y,
			U: uv[i].X,
			V: uv[i].Y,
		}
	}
	indices := make([]int32, numIndices)
	copy(indices, unsafe.Slice(seq.Indices, numIndices))

	vertexBytes := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), numVerts*int(unsafe.Sizeof(textVertex{})))
	indexBytes := unsafe.Slice((*byte)(unsafe.Pointer(&indices[0])), numIndices*4)

	transfer, err := device.CreateTransferBuffer(&sdl.GPUTransferBufferCreateInfo{
		Usage: sdl.GPU_TRANSFERBUFFERUSAGE_UPLOAD,
		Size:  uint32(len(vertexBytes) + len(indexBytes)),
	})
	if err != nil {
		return textDrawSequence{}, nil, false
	}
	ptr, err := device.MapTransferBuffer(transfer, false)
	if err != nil {
		device.ReleaseTransferBuffer(transfer)
		return textDrawSequence{}, nil, false
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(vertexBytes)+len(indexBytes))
	copy(dst, vertexBytes)
	copy(dst[len(vertexBytes):], indexBytes)
	device.UnmapTransferBuffer(transfer)

	vertexBuffer, err := device.CreateBuffer(&sdl.GPUBufferCreateInfo{
		Usage: sdl.GPU_BUFFERUSAGE_VERTEX,
		Size:  uint32(len(vertexBytes)),
	})
	if err != nil {
		device.ReleaseTransferBuffer(transfer)
		return textDrawSequence{}, nil, false
	}
	indexBuffer, err := device.CreateBuffer(&sdl.GPUBufferCreateInfo{
		Usage: sdl.GPU_BUFFERUSAGE_INDEX,
		Size:  uint32(len(indexBytes)),
	})
	if err != nil {
		device.ReleaseTransferBuffer(transfer)
		device.ReleaseBuffer(vertexBuffer)
		return textDrawSequence{}, nil, false
	}

	copyPass.UploadToGPUBuffer(
		&sdl.GPUTransferBufferLocation{TransferBuffer: transfer, Offset: 0},
		&sdl.GPUBufferRegion{Buffer: vertexBuffer, Offset: 0, Size: uint32(len(vertexBytes))},
		false,
	)
	copyPass.UploadToGPUBuffer(
		&sdl.GPUTransferBufferLocation{TransferBuffer: transfer, Offset: uint32(len(vertexBytes))},
		&sdl.GPUBufferRegion{Buffer: indexBuffer, Offset: 0, Size: uint32(len(indexBytes))},
		false,
	)

	drawSeq := textDrawSequence{
		VertexBuffer: vertexBuffer,
		IndexBuffer:  indexBuffer,
		NumIndices:   uint32(numIndices),
		Texture:      seq.AtlasTexture,
	}
	resources := []gpuResource{{Transfer: transfer}, {Buffer: vertexBuffer}, {Buffer: indexBuffer}}
	return drawSeq, resources, true
}

// PrepareTextDraws walks the tree updating every text box's ttf.Text and
// uploading its current glyph geometry (via one shared copy pass - copy
// passes can't run inside a render pass, so this must happen before
// BeginRenderPass). Returns every GPU resource created this frame, to be
// released once the command buffer recording this copy pass has been
// submitted.
func (b *Box) PrepareTextDraws(ctx *GPUContext, cmdbuf *sdl.GPUCommandBuffer) []gpuResource {
	copyPass := cmdbuf.BeginCopyPass()
	var resources []gpuResource
	b.prepareTextDraws(ctx, copyPass, &resources)
	copyPass.End()
	return resources
}

// prepareTextDraws only reads from ttfText - it doesn't create it or set its
// string/wrap width, unlike an earlier version of this function. That's all
// already done during layout (see ensureTTFText/updateTextSize in main.go),
// which runs once per MeasureLayout call rather than every single frame.
func (b *Box) prepareTextDraws(ctx *GPUContext, copyPass *sdl.GPUCopyPass, resources *[]gpuResource) {
	b.textSeqs = nil

	if b.ttfText != nil {
		originX := float32(b.Position.X + b.Padding.Left)
		originY := float32(b.Position.Y + b.Padding.Top)

		if seq, err := b.ttfText.GPUDrawData(); err == nil {
			for ; seq != nil; seq = seq.Next {
				drawSeq, res, ok := uploadTextSequence(ctx.Device, copyPass, seq, originX, originY)
				if ok {
					b.textSeqs = append(b.textSeqs, drawSeq)
					*resources = append(*resources, res...)
				}
			}
		}
	}

	for _, child := range b.Children {
		child.prepareTextDraws(ctx, copyPass, resources)
	}
}

// drawText draws every glyph sequence prepareTextDraws uploaded for this box
// this frame.
func (b *Box) drawText(cmdbuf *sdl.GPUCommandBuffer, pass *sdl.GPURenderPass, ctx *GPUContext, screen Vec2i) {
	if len(b.textSeqs) == 0 {
		return
	}

	pass.BindGraphicsPipeline(ctx.TextPipeline)
	su := screenUniform{ScreenW: float32(screen.X), ScreenH: float32(screen.Y)}
	cmdbuf.PushVertexUniformData(0, uniformBytes(&su))

	color := colorUniform{
		R: float32(b.TextColor.R) / 255,
		G: float32(b.TextColor.G) / 255,
		B: float32(b.TextColor.B) / 255,
		A: float32(b.TextColor.A) / 255,
	}
	cmdbuf.PushFragmentUniformData(0, uniformBytes(&color))

	for _, seq := range b.textSeqs {
		pass.BindVertexBuffers([]sdl.GPUBufferBinding{{Buffer: seq.VertexBuffer, Offset: 0}})
		pass.BindIndexBuffer(&sdl.GPUBufferBinding{Buffer: seq.IndexBuffer, Offset: 0}, sdl.GPU_INDEXELEMENTSIZE_32BIT)
		pass.BindFragmentSamplers([]sdl.GPUTextureSamplerBinding{
			{Texture: seq.Texture, Sampler: ctx.Sampler},
		})
		pass.DrawIndexedPrimitives(seq.NumIndices, 1, 0, 0, 0)
	}
}

// Render walks the box tree, drawing each box's background, then its image
// or text on top (mutually exclusive - see the Box.Text/GPUTexture docs),
// then recurses into children with the scissor rect narrowed to this box's
// bounds - same clip-then-recurse-then-restore shape the old SDL_Renderer
// Render used, just SetScissor instead of SetClipRect. Children are painted
// via paintOrder(b.Children) (box.go), not b.Children itself - sorting the
// real slice would also reorder layout, which must stay in the caller's
// declared order regardless of ZIndex. HitTest (box.go) uses the same
// paintOrder helper, so hit-testing always agrees with what's drawn on top.
func (b *Box) Render(ctx *GPUContext, cmdbuf *sdl.GPUCommandBuffer, pass *sdl.GPURenderPass, screen Vec2i, parent *Box) {
	b.drawBox(cmdbuf, pass, ctx, screen)
	if b.GPUTexture != nil {
		b.drawImage(cmdbuf, pass, ctx, screen)
	}
	b.drawText(cmdbuf, pass, ctx, screen)

	for _, child := range paintOrder(b.Children) {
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
