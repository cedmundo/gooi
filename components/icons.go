package components

import (
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/cedmundo/gooi/layout"
)

// Icons caches GPU textures loaded from disk, keyed by path, via
// layout.LoadGPUImage - mirrors Fonts, so IconLabel/IconButton hide GPU
// texture lifetime the same way Label/Button hide font lifetime.
type Icons struct {
	ctx      *layout.GPUContext
	textures map[string]iconEntry
}

type iconEntry struct {
	texture *sdl.GPUTexture
	size    layout.Vec2i
}

// NewIcons creates an Icons cache that loads textures via ctx.
func NewIcons(ctx *layout.GPUContext) *Icons {
	return &Icons{ctx: ctx, textures: make(map[string]iconEntry)}
}

// Get returns the cached texture+size for path, loading (and caching) it
// on first use.
func (i *Icons) Get(path string) (*sdl.GPUTexture, layout.Vec2i, error) {
	if e, ok := i.textures[path]; ok {
		return e.texture, e.size, nil
	}
	texture, size, err := layout.LoadGPUImage(i.ctx, path)
	if err != nil {
		return nil, layout.Vec2i{}, err
	}
	i.textures[path] = iconEntry{texture: texture, size: size}
	return texture, size, nil
}

// Close releases every texture this cache has loaded. Call once, after
// every component built from it is done rendering - mirrors Fonts.Close.
func (i *Icons) Close() {
	for _, e := range i.textures {
		i.ctx.Device.ReleaseTexture(e.texture)
	}
	i.textures = nil
}
