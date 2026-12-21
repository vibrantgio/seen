package svg

import (
	"errors"
	"io"
	"os"
	"strconv"
)

const SVG_NS = "http://www.w3.org/2000/svg"

type SVG struct{ *Element }

func NewSVG(id string, width, height int) (*SVG, error) {
	svg := NewDom().CreateElementNS(SVG_NS, "svg")
	if svg == nil {
		return nil, errors.New("failed to create svg element")
	}
	svg.SetAttribute("xmlns", SVG_NS)
	svg.SetAttribute("version", "1.1")
	if id != "" {
		svg.SetAttribute("id", id)
	}
	svg.SetAttribute("width", strconv.Itoa(width))
	svg.SetAttribute("height", strconv.Itoa(height))
	return &SVG{svg}, nil
}

func (svg *SVG) WriteDocumentTo(w io.Writer) (n int64, err error) {
	sn, err := io.WriteString(w, `<?xml version="1.0" standalone="yes"?>`+"\n")
	n += int64(sn)
	if err != nil {
		return
	}
	sn, err = io.WriteString(w, `<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">`+"\n")
	n += int64(sn)
	if err != nil {
		return
	}
	en, err := svg.WriteTo(w)
	n += en
	return
}

func (svg *SVG) SaveToFile(filePath string) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = svg.WriteDocumentTo(f)
	return err
}
