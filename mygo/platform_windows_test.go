package main

import (
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestPxToDip(t *testing.T) {
	cases := []struct {
		px   int32
		dpi  int
		want float32
	}{
		{960, 96, 960},
		{960, 120, 768},
		{1920, 144, 1280},
		{100, 0, 100},
		{0, 144, 0},
		{-192, 192, -96},
	}
	for _, c := range cases {
		if got := pxToDip(c.px, c.dpi); got != c.want {
			t.Errorf("pxToDip(%d, %d) = %v, want %v", c.px, c.dpi, got, c.want)
		}
	}
	if got := dipPoint(1200, 240, 120); got != (V2{960, 192}) {
		t.Errorf("dipPoint = %v, want {960 192}", got)
	}
}

func wheelData(delta int32) uint32 {
	return uint32(uint16(int16(delta))) << 16
}

func TestHookCallbacksPure(t *testing.T) {
	p := &winPlatform{dpiCache: make(map[uintptr]uint32)}

	p.onMouse(wmLButtonDown, &msllHookStruct{})
	p.onMouse(wmLButtonDown, &msllHookStruct{})
	p.onMouse(wmRButtonDown, &msllHookStruct{})
	p.onMouse(wmMButtonDown, &msllHookStruct{})
	p.onMouse(wmMouseWheel, &msllHookStruct{MouseData: wheelData(120)})
	p.onMouse(wmMouseWheel, &msllHookStruct{MouseData: wheelData(-120)})
	p.onMouse(wmMouseHWheel, &msllHookStruct{MouseData: wheelData(120)})

	p.onKeyboard(wmKeyDown, &kbdllHookStruct{VkCode: 0x41})
	p.onKeyboard(wmKeyDown, &kbdllHookStruct{VkCode: 0x42})
	p.onKeyboard(wmKeyDown, &kbdllHookStruct{VkCode: vkVolumeUp})

	st := p.Poll(time.Now())
	if st.Mouse.LeftClicks != 2 || st.Mouse.RightClicks != 1 || st.Mouse.OtherClicks != 1 {
		t.Errorf("clicks = %d/%d/%d, want 2/1/1", st.Mouse.LeftClicks, st.Mouse.RightClicks, st.Mouse.OtherClicks)
	}
	if st.Mouse.Scroll != 120 {
		t.Errorf("scroll = %v, want 120", st.Mouse.Scroll)
	}
	if st.TypingEvents != 3 {
		t.Errorf("typing = %d, want 3", st.TypingEvents)
	}
	if st.Mouse.Volume == nil {
		t.Fatal("volume = nil, want fallback pointer")
	}
	if *st.Mouse.Volume != 0.7 {
		t.Errorf("volume = %v, want 0.7 fallback", *st.Mouse.Volume)
	}

	st = p.Poll(time.Now())
	if st.Mouse.LeftClicks != 0 || st.Mouse.RightClicks != 0 || st.Mouse.OtherClicks != 0 {
		t.Errorf("second poll clicks = %d/%d/%d, want 0/0/0", st.Mouse.LeftClicks, st.Mouse.RightClicks, st.Mouse.OtherClicks)
	}
	if st.Mouse.Scroll != 0 {
		t.Errorf("second poll scroll = %v, want 0", st.Mouse.Scroll)
	}
	if st.Mouse.Volume != nil {
		t.Errorf("second poll volume = %v, want nil", *st.Mouse.Volume)
	}
	if st.TypingEvents != 3 {
		t.Errorf("second poll typing = %d, want cumulative 3", st.TypingEvents)
	}

	p.onKeyboard(wmSysKeyDown, &kbdllHookStruct{VkCode: vkVolumeMute})
	p.onKeyboard(wmKeyDown, &kbdllHookStruct{VkCode: vkVolumeDown})
	p.onKeyboard(wmKeyUp, &kbdllHookStruct{VkCode: vkVolumeUp})
	st = p.Poll(time.Now())
	if st.TypingEvents != 5 {
		t.Errorf("typing after syskeydown = %d, want 5", st.TypingEvents)
	}
	if st.Mouse.Volume == nil || *st.Mouse.Volume != 0.7 {
		t.Errorf("volume after mute/down keys = %v, want 0.7 pointer", st.Mouse.Volume)
	}
	st = p.Poll(time.Now())
	if st.Mouse.Volume != nil {
		t.Errorf("volume should be consumed once, got %v", *st.Mouse.Volume)
	}
}

var procSendInput = user32.NewProc("SendInput")

func sendWheel(delta int32) bool {
	in := inputMouse{Type: inpMouse, Mi: mouseInput{DWFlags: mouseeventfWheel, MouseData: uint32(delta)}}
	r, _, _ := procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), uintptr(unsafe.Sizeof(in)))
	return r == 1
}

func TestHooksLive(t *testing.T) {
	if os.Getenv("CATCURSOR_OS_TESTS") != "1" {
		t.Skip("set CATCURSOR_OS_TESTS=1 to run live Win32 hook/cursor test")
	}
	plat := NewPlatform()
	defer func() {
		plat.KeepCursorHidden(false)
		plat.Shutdown()
		plat.Shutdown()
	}()

	plat.KeepCursorHidden(true)
	time.Sleep(50 * time.Millisecond)
	_ = plat.Poll(time.Now())

	if !sendWheel(120) {
		t.Fatal("SendInput wheel failed")
	}
	got := 0.0
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && got == 0 {
		st := plat.Poll(time.Now())
		if st.Mouse.Scroll != 0 {
			got = st.Mouse.Scroll
		} else {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if got != 120 {
		t.Fatalf("live wheel scroll = %v, want 120", got)
	}

	plat.KeepCursorHidden(false)
	time.Sleep(50 * time.Millisecond)
	ci := getCursorInfoWin()
	if ci.Flags&cursorShowing == 0 {
		t.Fatalf("cursor not showing after restore: flags=%#x", ci.Flags)
	}

	plat.KeepCursorHidden(true)
	time.Sleep(30 * time.Millisecond)
	plat.Shutdown()
	ci = getCursorInfoWin()
	if ci.Flags&cursorShowing == 0 {
		t.Fatalf("cursor not showing after Shutdown restore: flags=%#x", ci.Flags)
	}
}
