package main

import "time"

type InputState struct {
	Mouse        MouseSample
	TypingEvents uint64
	CursorArrow  bool
}

type Platform interface {
	Poll(now time.Time) InputState
	KeepCursorHidden(hidden bool)
	Shutdown()
}

func pxToDip(px int32, dpi int) float32 {
	if dpi <= 0 {
		dpi = 96
	}
	return float32(px) * 96 / float32(dpi)
}

func dipPoint(px, py int32, dpi int) V2 {
	return V2{pxToDip(px, dpi), pxToDip(py, dpi)}
}
