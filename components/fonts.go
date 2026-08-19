package components

import "github.com/Zyko0/go-sdl3/ttf"

// Fonts caches opened *ttf.Font handles keyed by (path, size), so any number
// of Style values that agree on FontPath+FontSize share one Font instance
// instead of each opening (and leaking) their own. SDL3_ttf bakes point size
// into the Font object at open time - Font.SetSize exists, but mutates that
// same shared handle for every box already referencing it, so resizing an
// already-cached Font in place isn't safe here; a distinct size always gets
// its own Font instance instead.
type Fonts struct {
	fonts map[fontKey]*ttf.Font
}

type fontKey struct {
	path string
	size float32
}

func NewFonts() *Fonts {
	return &Fonts{fonts: make(map[fontKey]*ttf.Font)}
}

// Get returns the cached *ttf.Font for path+size, opening (and caching) it
// on first use.
func (f *Fonts) Get(path string, size float32) (*ttf.Font, error) {
	key := fontKey{path, size}
	if font, ok := f.fonts[key]; ok {
		return font, nil
	}
	font, err := ttf.OpenFont(path, size)
	if err != nil {
		return nil, err
	}
	f.fonts[key] = font
	return font, nil
}

// Close releases every font this cache has opened. Call once, after every
// component built from it is done rendering - mirrors the
// GPUContext.Destroy/font.Close lifecycle cmd/example-layout already uses.
func (f *Fonts) Close() {
	for _, font := range f.fonts {
		font.Close()
	}
	f.fonts = nil
}
