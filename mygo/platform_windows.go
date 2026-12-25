//go:build windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")

	procGetCursorPos               = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState           = user32.NewProc("GetAsyncKeyState")
	procSetWindowsHookExW          = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx        = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx             = user32.NewProc("CallNextHookEx")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procPostThreadMessageW         = user32.NewProc("PostThreadMessageW")
	procGetCursorInfo              = user32.NewProc("GetCursorInfo")
	procSetSystemCursor            = user32.NewProc("SetSystemCursor")
	procCreateCursor               = user32.NewProc("CreateCursor")
	procLoadCursorW                = user32.NewProc("LoadCursorW")
	procSystemParametersInfoW      = user32.NewProc("SystemParametersInfoW")
	procGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	procFindWindowW                = user32.NewProc("FindWindowW")
	procIsWindowVisible            = user32.NewProc("IsWindowVisible")
	procMonitorFromPoint           = user32.NewProc("MonitorFromPoint")
	procGetCurrentThreadId         = kernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW           = kernel32.NewProc("GetModuleHandleW")
	procOpenProcess                = kernel32.NewProc("OpenProcess")
	procQueryFullProcessImageNameW = kernel32.NewProc("QueryFullProcessImageNameW")
	procCloseHandle                = kernel32.NewProc("CloseHandle")
	procCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	procCoCreateInstance           = ole32.NewProc("CoCreateInstance")
	procCoUninitialize             = ole32.NewProc("CoUninitialize")
	procGetDpiForMonitor           = shcore.NewProc("GetDpiForMonitor")
)

const (
	whMouseLL    = 14
	whKeyboardLL = 13

	wmLButtonDown = 0x0201
	wmRButtonDown = 0x0204
	wmMButtonDown = 0x0207
	wmMouseWheel  = 0x020A
	wmMouseHWheel = 0x020E
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmAppStop     = 0x8001

	vkLButton    = 0x01
	vkRButton    = 0x02
	vkMButton    = 0x04
	vkVolumeMute = 0xAD
	vkVolumeDown = 0xAE
	vkVolumeUp   = 0xAF

	ocrNormal     = 32512
	idcArrow      = 32512
	spiSetCursors = 0x0057
	cursorShowing = 0x0001

	monitorDefaultToNearest = 2
	monitorDpiEffective     = 0

	processQueryLimited = 0x1000
)

type pointWin struct{ X, Y int32 }

type msgWin struct {
	HWnd    uintptr
	Message uint32
	_       uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	_       uint32
	Pt      pointWin
}

type msllHookStruct struct {
	Pt        pointWin
	MouseData uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type kbdllHookStruct struct {
	VkCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type mouseInput struct {
	DX, DY    int32
	MouseData uint32
	DWFlags   uint32
	Time      uint32
	ExtraInfo uintptr
}

type inputMouse struct {
	Type uint32
	_    uint32
	Mi   mouseInput
}

type cursorInfoWin struct {
	CbSize  uint32
	Flags   uint32
	HCursor uintptr
	Pt      pointWin
}

type guid16 struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

const (
	inpMouse          = 0
	mouseeventfWheel  = 0x0800
	mouseeventfHWheel = 0x1000
)

var menuClassName = [7]uint16{'#', '3', '2', '7', '6', '8', 0}

func pCallWin(p *syscall.LazyProc, args ...uintptr) uintptr {
	r, _, _ := p.Call(args...)
	return r
}

type hookThread struct {
	tid  uint32
	done chan struct{}
}

type volumeWorker struct {
	mu       sync.Mutex
	known    bool
	level    float32
	pending  *float32
	stopCh   chan struct{}
	stopOnce sync.Once
	doneCh   chan struct{}
}

func (w *volumeWorker) stop() {
	w.stopOnce.Do(func() { close(w.stopCh) })
}

func (w *volumeWorker) takePending() *float32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pending == nil {
		return nil
	}
	v := *w.pending
	w.pending = nil
	return &v
}

func (w *volumeWorker) currentOr(def float32) float32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.known {
		return w.level
	}
	return def
}

func (w *volumeWorker) observe(v float32) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.known {
		d := v - w.level
		if d < 0 {
			d = -d
		}
		if d > 0.004 {
			cp := v
			w.pending = &cp
		}
	}
	w.known = true
	w.level = v
}

func startVolumeWorker() *volumeWorker {
	w := &volumeWorker{stopCh: make(chan struct{}), doneCh: make(chan struct{})}
	go w.run()
	return w
}

func comCallWin(obj unsafe.Pointer, idx int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*unsafe.Pointer)(unsafe.Pointer(uintptr(vtbl) + uintptr(idx)*8))
	r, _, _ := syscall.SyscallN(uintptr(fn), append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func (w *volumeWorker) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.doneCh)

	hr := pCallWin(procCoInitializeEx, 0, 0)
	if hr == 0x80010106 {
		hr = pCallWin(procCoInitializeEx, 0, 2)
	}
	if hr != 0 && hr != 1 {
		return
	}
	defer pCallWin(procCoUninitialize)

	clsidEnum := guid16{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidEnum := guid16{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidEP := guid16{Data1: 0x5CDF2C82, Data2: 0x841E, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}

	var enumPtr, devPtr, epPtr unsafe.Pointer
	release := func(p *unsafe.Pointer) {
		if *p != nil {
			comCallWin(*p, 2)
			*p = nil
		}
	}
	defer func() {
		release(&epPtr)
		release(&devPtr)
		release(&enumPtr)
	}()

	wait := func(d time.Duration) bool {
		select {
		case <-w.stopCh:
			return false
		case <-time.After(d):
			return true
		}
	}

	for {
		select {
		case <-w.stopCh:
			return
		default:
		}
		if enumPtr == nil {
			if pCallWin(procCoCreateInstance, uintptr(unsafe.Pointer(&clsidEnum)), 0, 23, uintptr(unsafe.Pointer(&iidEnum)), uintptr(unsafe.Pointer(&enumPtr))) != 0 || enumPtr == nil {
				enumPtr = nil
				if !wait(time.Second) {
					return
				}
				continue
			}
		}
		if epPtr == nil {
			for _, role := range []uintptr{0, 1, 2} {
				devPtr = nil
				if comCallWin(enumPtr, 4, 0, role, uintptr(unsafe.Pointer(&devPtr))) == 0 && devPtr != nil {
					break
				}
				devPtr = nil
			}
			if devPtr == nil {
				if !wait(time.Second) {
					return
				}
				continue
			}
			epPtr = nil
			if comCallWin(devPtr, 3, uintptr(unsafe.Pointer(&iidEP)), 23, 0, uintptr(unsafe.Pointer(&epPtr))) != 0 || epPtr == nil {
				epPtr = nil
				release(&devPtr)
				if !wait(time.Second) {
					return
				}
				continue
			}
		}
		var vol float32
		if comCallWin(epPtr, 9, uintptr(unsafe.Pointer(&vol))) == 0 {
			var mute int32
			if comCallWin(epPtr, 15, uintptr(unsafe.Pointer(&mute))) == 0 && mute != 0 {
				vol = 0
			}
			w.observe(vol)
		} else {
			release(&epPtr)
			release(&devPtr)
		}
		if !wait(200 * time.Millisecond) {
			return
		}
	}
}

type winPlatform struct {
	leftClicks  atomic.Int64
	rightClicks atomic.Int64
	otherClicks atomic.Int64
	scrollAcc   atomic.Int64
	typing      atomic.Uint64
	volKeys     atomic.Int64

	mu            sync.Mutex
	dpiCache      map[uintptr]uint32
	lastSlow      time.Time
	lastExe       string
	busyUntil     time.Time
	menuOpen      bool
	cursorArrow   bool
	arrowHandle   uintptr
	hInst         uintptr
	transparent   uintptr
	desiredHidden bool
	appliedHidden bool

	mouseHook *hookThread
	kbHook    *hookThread
	vol       *volumeWorker

	shuttingDown atomic.Bool
	shutdownOnce sync.Once
}

func NewPlatform() Platform {
	p := &winPlatform{dpiCache: make(map[uintptr]uint32)}
	p.hInst = pCallWin(procGetModuleHandleW, 0)
	pCallWin(procSystemParametersInfoW, spiSetCursors, 0, 0, 0)
	p.arrowHandle = pCallWin(procLoadCursorW, 0, uintptr(idcArrow))
	p.mouseHook = p.startMouseHook()
	p.kbHook = p.startKeyboardHook()
	p.vol = startVolumeWorker()
	if _, exe, fgPid := foregroundExe(); fgPid != uint32(os.Getpid()) {
		p.lastExe = exe
	}
	p.cursorArrow = p.isArrowCursor()
	return p
}

func (p *winPlatform) onMouse(msg uint32, hs *msllHookStruct) {
	if hs == nil {
		return
	}
	switch msg {
	case wmLButtonDown:
		p.leftClicks.Add(1)
	case wmRButtonDown:
		p.rightClicks.Add(1)
	case wmMButtonDown:
		p.otherClicks.Add(1)
	case wmMouseWheel, wmMouseHWheel:
		p.scrollAcc.Add(int64(int16(hs.MouseData >> 16)))
	}
}

func (p *winPlatform) onKeyboard(msg uint32, ks *kbdllHookStruct) {
	if ks == nil {
		return
	}
	if msg != wmKeyDown && msg != wmSysKeyDown {
		return
	}
	p.typing.Add(1)
	switch ks.VkCode {
	case vkVolumeUp, vkVolumeDown, vkVolumeMute:
		p.volKeys.Add(1)
	}
}

func (p *winPlatform) startMouseHook() *hookThread {
	ht := &hookThread{done: make(chan struct{})}
	tidCh := make(chan uint32, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(ht.done)
		tid := uint32(pCallWin(procGetCurrentThreadId))
		ht.tid = tid
		tidCh <- tid
		cb := syscall.NewCallback(func(code int, wparam, lparam unsafe.Pointer) uintptr {
			if code >= 0 && lparam != nil {
				p.onMouse(uint32(uintptr(wparam)), (*msllHookStruct)(lparam))
			}
			return pCallWin(procCallNextHookEx, 0, uintptr(code), uintptr(wparam), uintptr(lparam))
		})
		h := pCallWin(procSetWindowsHookExW, whMouseLL, cb, 0, 0)
		if h == 0 {
			return
		}
		defer pCallWin(procUnhookWindowsHookEx, h)
		var m msgWin
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if r == 0 || r == ^uintptr(0) || m.Message == wmAppStop {
				break
			}
		}
	}()
	ht.tid = <-tidCh
	return ht
}

func (p *winPlatform) startKeyboardHook() *hookThread {
	ht := &hookThread{done: make(chan struct{})}
	tidCh := make(chan uint32, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(ht.done)
		tid := uint32(pCallWin(procGetCurrentThreadId))
		ht.tid = tid
		tidCh <- tid
		cb := syscall.NewCallback(func(code int, wparam, lparam unsafe.Pointer) uintptr {
			if code >= 0 && lparam != nil {
				p.onKeyboard(uint32(uintptr(wparam)), (*kbdllHookStruct)(lparam))
			}
			return pCallWin(procCallNextHookEx, 0, uintptr(code), uintptr(wparam), uintptr(lparam))
		})
		h := pCallWin(procSetWindowsHookExW, whKeyboardLL, cb, 0, 0)
		if h == 0 {
			return
		}
		defer pCallWin(procUnhookWindowsHookEx, h)
		var m msgWin
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if r == 0 || r == ^uintptr(0) || m.Message == wmAppStop {
				break
			}
		}
	}()
	ht.tid = <-tidCh
	return ht
}

func (p *winPlatform) dpiFor(pt pointWin) int {
	defer func() { _ = recover() }()
	mon := pCallWin(procMonitorFromPoint, uintptr(unsafe.Pointer(&pt)), monitorDefaultToNearest)
	if mon == 0 {
		return 96
	}
	p.mu.Lock()
	if p.dpiCache == nil {
		p.dpiCache = make(map[uintptr]uint32)
	}
	if dpi, ok := p.dpiCache[mon]; ok {
		p.mu.Unlock()
		if dpi == 0 {
			return 96
		}
		return int(dpi)
	}
	p.mu.Unlock()
	var dx, dy uint32
	dpi := uint32(96)
	if r, _, _ := procGetDpiForMonitor.Call(mon, monitorDpiEffective, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == 0 && dx != 0 {
		dpi = dx
	}
	p.mu.Lock()
	p.dpiCache[mon] = dpi
	p.mu.Unlock()
	return int(dpi)
}

func (p *winPlatform) isArrowCursor() bool {
	ci := getCursorInfoWin()
	return p.arrowHandle != 0 && ci.HCursor == p.arrowHandle
}

func getCursorInfoWin() cursorInfoWin {
	var ci cursorInfoWin
	ci.CbSize = uint32(unsafe.Sizeof(ci))
	pCallWin(procGetCursorInfo, uintptr(unsafe.Pointer(&ci)))
	return ci
}

func foregroundExe() (uintptr, string, uint32) {
	hwnd := pCallWin(procGetForegroundWindow)
	if hwnd == 0 {
		return 0, "", 0
	}
	var pid uint32
	pCallWin(procGetWindowThreadProcessId, hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return hwnd, "", 0
	}
	exe := ""
	h := pCallWin(procOpenProcess, processQueryLimited, 0, uintptr(pid))
	if h != 0 {
		var buf [1024]uint16
		n := uint32(len(buf))
		if r, _, _ := procQueryFullProcessImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); r != 0 {
			exe = filepath.Base(syscall.UTF16ToString(buf[:n]))
		}
		pCallWin(procCloseHandle, h)
	}
	return hwnd, exe, pid
}

func (p *winPlatform) slowLocked(now time.Time) {
	hwnd, exe, fgPid := foregroundExe()
	if hwnd != 0 && fgPid != 0 && fgPid != uint32(os.Getpid()) && exe != "" {
		if exe != p.lastExe {
			p.busyUntil = now.Add(12 * time.Second)
			p.lastExe = exe
		}
	}
	mw := pCallWin(procFindWindowW, uintptr(unsafe.Pointer(&menuClassName[0])), 0)
	p.menuOpen = mw != 0 && pCallWin(procIsWindowVisible, mw) != 0
	p.cursorArrow = p.isArrowCursor()
	if p.desiredHidden {
		p.applyTransparentLocked()
	}
}

func (p *winPlatform) transparentCursorLocked() uintptr {
	if p.transparent != 0 {
		return p.transparent
	}
	var andMask [128]byte
	for i := range andMask {
		andMask[i] = 0xFF
	}
	var xorMask [128]byte
	p.transparent = pCallWin(procCreateCursor, p.hInst, 0, 0, 32, 32, uintptr(unsafe.Pointer(&andMask[0])), uintptr(unsafe.Pointer(&xorMask[0])))
	return p.transparent
}

func (p *winPlatform) applyTransparentLocked() bool {
	h := p.transparentCursorLocked()
	if h == 0 {
		return false
	}
	if pCallWin(procSetSystemCursor, h, ocrNormal) != 0 {
		p.appliedHidden = true
		return true
	}
	return false
}

func (p *winPlatform) restoreCursorsLocked() {
	pCallWin(procSystemParametersInfoW, spiSetCursors, 0, 0, 0)
	p.appliedHidden = false
}

func asyncDown(vk uintptr) bool {
	return pCallWin(procGetAsyncKeyState, vk)&0x8000 != 0
}

func (p *winPlatform) Poll(now time.Time) InputState {
	var st InputState
	var pt pointWin
	pCallWin(procGetCursorPos, uintptr(unsafe.Pointer(&pt)))
	st.Mouse.P = dipPoint(pt.X, pt.Y, p.dpiFor(pt))
	st.Mouse.Left = asyncDown(vkLButton)
	st.Mouse.Right = asyncDown(vkRButton)
	st.Mouse.Other = asyncDown(vkMButton)
	st.Mouse.LeftClicks = int(p.leftClicks.Swap(0))
	st.Mouse.RightClicks = int(p.rightClicks.Swap(0))
	st.Mouse.OtherClicks = int(p.otherClicks.Swap(0))
	st.Mouse.Scroll = float64(p.scrollAcc.Swap(0))
	st.TypingEvents = p.typing.Load()
	volKeys := p.volKeys.Swap(0)

	p.mu.Lock()
	if p.lastSlow.IsZero() || now.Sub(p.lastSlow) >= 200*time.Millisecond {
		p.lastSlow = now
		p.slowLocked(now)
	}
	st.Mouse.Busy = !p.busyUntil.IsZero() && now.Before(p.busyUntil)
	st.Mouse.Small = p.menuOpen
	st.CursorArrow = p.cursorArrow
	p.mu.Unlock()

	if p.vol != nil {
		if pend := p.vol.takePending(); pend != nil {
			st.Mouse.Volume = pend
		} else if volKeys > 0 {
			v := p.vol.currentOr(0.7)
			st.Mouse.Volume = &v
		}
	} else if volKeys > 0 {
		v := float32(0.7)
		st.Mouse.Volume = &v
	}
	return st
}

func (p *winPlatform) KeepCursorHidden(hidden bool) {
	if p.shuttingDown.Load() {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.shuttingDown.Load() {
		return
	}
	p.desiredHidden = hidden
	if hidden {
		if !p.appliedHidden {
			p.applyTransparentLocked()
		}
	} else if p.appliedHidden {
		p.restoreCursorsLocked()
	}
}

func (p *winPlatform) Shutdown() {
	p.shutdownOnce.Do(func() {
		p.shuttingDown.Store(true)
		for _, ht := range []*hookThread{p.mouseHook, p.kbHook} {
			if ht == nil {
				continue
			}
			if ht.tid != 0 {
				pCallWin(procPostThreadMessageW, uintptr(ht.tid), wmAppStop, 0, 0)
			}
			select {
			case <-ht.done:
			case <-time.After(2 * time.Second):
			}
		}
		if p.vol != nil {
			p.vol.stop()
			select {
			case <-p.vol.doneCh:
			case <-time.After(2 * time.Second):
			}
		}
		p.mu.Lock()
		if p.appliedHidden {
			p.restoreCursorsLocked()
		}
		p.mu.Unlock()
	})
}
