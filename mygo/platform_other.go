//go:build !windows

package main

import (
	"time"

	"github.com/egoist/mygo"
)

type otherPlatform struct{}

func NewPlatform() Platform { return &otherPlatform{} }

func (p *otherPlatform) Poll(now time.Time) (st InputState) {
	st.CursorArrow = true
	defer func() {
		if recover() != nil {
			st = InputState{CursorArrow: true}
		}
	}()
	if !mygo.App.IsReady() {
		return st
	}
	pt := mygo.Screen.CursorScreenPoint()
	st.Mouse.P = V2{float32(pt.X), float32(pt.Y)}
	return st
}

func (p *otherPlatform) KeepCursorHidden(hidden bool) {}

func (p *otherPlatform) Shutdown() {}
