package face

import (
	"strconv"

	"github.com/vibrantgio/seen/color"
)

type Faces []Face

func (s Faces) SetColorFrom(source color.Source) (err error) {
	err = nil
	for i := range s {
		if err = s[i].SetFill(source.Read()); err != nil {
			return
		}
	}
	return
}

func (s Faces) SetFill(value any) (err error) {
	for i := range s {
		if err = s[i].SetFill(value); err != nil {
			return
		}
	}
	return
}

func (s Faces) SetStroke(value any) (err error) {
	for i := range s {
		if err = s[i].SetStroke(value); err != nil {
			return
		}
	}
	return
}

func (s Faces) SetStrokeWidth(value int) {
	for i := range s {
		s[i].Options["stroke-width"] = strconv.Itoa(value)
	}
}

func (s Faces) SetShowBackfaces(value bool) {
	for i := range s {
		s[i].ShowBackfaces = value
	}
}
