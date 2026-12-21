package color

type SourceOption interface {
	Value() float64
}

type Drift float64

func (v Drift) Value() float64 { return float64(v) }

// In the range [0-1]; the default is a random value.
type Hue float64

func (v Hue) Value() float64 { return float64(v) }

type Sat float64

func (v Sat) Value() float64 { return float64(v) }

type Lit float64

func (v Lit) Value() float64 { return float64(v) }

type Opacity float64

func (v Opacity) Value() float64 { return float64(v) }
