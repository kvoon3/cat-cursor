package main

import (
	"encoding/json"
	"image"
	"sync"

	"github.com/egoist/mygo"
	xdraw "golang.org/x/image/draw"
)

// Icon PNGs are rendered from the CPU stills (StillHead/StillThumb/
// StillAppIcon), so they are generation-heavy (~70 ms): cache by style
// content. The mutex guards the caches; rendering itself is pure.

func styleKey(st Style) string {
	data, err := json.Marshal(st)
	if err != nil {
		return st.ID
	}
	return string(data)
}

func scaleToPNG(src image.Image, size int) []byte {
	if size < 1 {
		size = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	xdraw.ApproxBiLinear.Scale(out, out.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	return PNGEncode(out)
}

var iconCacheMu sync.Mutex
var (
	trayPNGCache  = map[string][]byte{}
	appPNGCache   = map[string][]byte{}
	menuIconCache = map[string]*mygo.MenuIcon{}
)

// trayIconPNG is the 32x32 tray icon for a style.
func trayIconPNG(st Style) []byte {
	key := styleKey(st)
	iconCacheMu.Lock()
	if png, ok := trayPNGCache[key]; ok {
		iconCacheMu.Unlock()
		return png
	}
	iconCacheMu.Unlock()
	png := scaleToPNG(StillHead(st, 66), 32)
	iconCacheMu.Lock()
	trayPNGCache[key] = png
	iconCacheMu.Unlock()
	return png
}

// appIconPNG is the 512px application icon for a style.
func appIconPNG(st Style) []byte {
	key := styleKey(st)
	iconCacheMu.Lock()
	if png, ok := appPNGCache[key]; ok {
		iconCacheMu.Unlock()
		return png
	}
	iconCacheMu.Unlock()
	png := PNGEncode(StillAppIcon(st, 512))
	iconCacheMu.Lock()
	appPNGCache[key] = png
	iconCacheMu.Unlock()
	return png
}

// menuIconFor is the 64x64 style-menu thumbnail icon, or nil on failure.
func menuIconFor(st Style) *mygo.MenuIcon {
	key := styleKey(st)
	iconCacheMu.Lock()
	if ic, ok := menuIconCache[key]; ok {
		iconCacheMu.Unlock()
		return ic
	}
	iconCacheMu.Unlock()
	ic, err := mygo.NewMenuIcon(scaleToPNG(StillThumb(st), 64), false)
	if err != nil || ic == nil {
		return nil
	}
	iconCacheMu.Lock()
	menuIconCache[key] = ic
	iconCacheMu.Unlock()
	return ic
}
