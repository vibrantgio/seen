package gio

import (
	"image"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
)

// The result is the wakeup that the frame asked for.
func frame(ctx *Context, r *input.Router) (time.Time, bool) {
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Now: time.Now(), Source: r.Source(), Constraints: layout.Exact(image.Pt(100, 100))}
	ctx.Process(gtx)
	r.Frame(ops)
	return r.WakeupTime()
}

func TestAContextWithNothingScheduledAsksForNoFrame(t *testing.T) {
	var r input.Router
	if at, ok := frame(NewContext(new(app.Window)), &r); ok {
		t.Fatalf("frame asked for a wakeup at %v; want none", at)
	}
}

func TestARunningAnimationAsksForTheFrameOfItsNextTick(t *testing.T) {
	ctx := NewContext(new(app.Window))
	ticks := 0
	a := ctx.Animate().OnBefore(func(_, _ time.Duration) { ticks++ }).Start()
	defer a.Stop()

	var r input.Router
	start := time.Now()
	deadline := start.Add(300 * time.Millisecond)
	frames := 0
	for time.Now().Before(deadline) {
		before := time.Now()
		at, ok := frame(ctx, &r)
		frames++
		if !ok {
			t.Fatalf("frame %d asked for no wakeup; want the next tick's", frames)
		}
		if !at.After(before) {
			t.Fatalf("frame %d asked for a wakeup at once (at %v, frame began %v); want the next tick's due time", frames, at, before)
		}
		time.Sleep(time.Until(at))
	}
	// About ten ticks of 30 ms fit in 300 ms; a frame per tick keeps the two
	// counts close.
	if ticks < 5 || frames > ticks+2 {
		t.Fatalf("%d frames for %d ticks; want one frame per tick", frames, ticks)
	}
}

func TestAStoppedAnimationAsksForNoFrame(t *testing.T) {
	ctx := NewContext(new(app.Window))
	a := ctx.Animate().Start()
	a.Stop()
	var r input.Router
	if at, ok := frame(ctx, &r); ok {
		t.Fatalf("frame asked for a wakeup at %v after Stop; want none", at)
	}
}
