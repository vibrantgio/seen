package drag

import (
	"math"
	"time"
)

type InertialMotion struct {
	// The fraction taken off the remaining motion on every call to Damp: 0.1
	// takes off 10%.
	InertiaExtinction float64

	// The duration of the smoothing low pass filter.
	SmoothingTimeout time.Duration

	// The expected time between calls to Get.
	InertiaDelay time.Duration

	// In pixels per millisecond.
	dx, dy float64
}

var DefaultInertialMotion = InertialMotion{
	InertiaExtinction: 0.1,
	SmoothingTimeout:  300 * time.Millisecond,
	InertiaDelay:      30 * time.Millisecond,
}

func (i *InertialMotion) Get() (dx, dy float64) {
	scale := 1000.0 / float64(i.InertiaDelay.Milliseconds())
	return i.dx * scale, i.dy * scale
}

func (i *InertialMotion) Reset() {
	i.dx, i.dy = 0, 0
}

// dt is the duration of the period in which dx,dy were accrued.
func (i *InertialMotion) Update(dx, dy float64, dt time.Duration) {
	dtms := float64(dt.Milliseconds())
	stms := float64(i.SmoothingTimeout.Milliseconds())
	dx, dy = dx/math.Max(dtms, 1), dy/math.Max(dtms, 1)
	// On initial update take dx,dy as is.
	if i.dx == 0 && i.dy == 0 {
		dtms = stms
	}
	t := math.Min(1, dtms/stms)
	i.dx, i.dy = t*dx+(1.0-t)*i.dx, t*dy+(1.0-t)*i.dy
}

// Damping slows the motion once the user has stopped dragging.
func (i *InertialMotion) Damp() *InertialMotion {
	i.dx, i.dy = i.dx*(1-i.InertiaExtinction), i.dy*(1-i.InertiaExtinction)
	return i
}
