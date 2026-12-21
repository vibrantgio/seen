package svg

import "github.com/vibrantgio/seen/canvas"

type Canvas struct {
	group  *Element
	path   *Path
	text   *Text
	circle *Circle
	rect   *Rect
	i      int
}

var _ canvas.Canvas = (*Canvas)(nil)

func NewCanvas(group *Element, precision *int) *Canvas {
	c := &Canvas{}
	c.group = group
	c.path = newPath(c.elementFactory, precision)
	c.text = newText(c.elementFactory, precision)
	c.circle = newCircle(c.elementFactory, precision)
	c.rect = newRect(c.elementFactory, precision)
	return c
}

func (c *Canvas) elementFactory(tag string) *Element {
	children := c.group.ChildNodes
	if c.i >= len(children) {
		path := c.group.CreateElementNS(SVG_NS, tag)
		c.group.AppendChild(path)
		c.i++
		return path
	}

	current := children[c.i]
	if current.Tag == tag {
		c.i++
		return current
	}

	path := c.group.CreateElementNS(SVG_NS, tag)
	c.group.ReplaceChild(path, current)
	c.i++
	return path
}

func (c *Canvas) Path() canvas.PathPainter {
	c.path.Clear()
	return c.path
}

func (c *Canvas) Rect() canvas.RectPainter {
	c.rect.Clear()
	return c.rect
}

func (c *Canvas) Circle() canvas.CirclePainter {
	c.circle.Clear()
	return c.circle
}

func (c *Canvas) Text() canvas.TextPainter {
	return c.text
}

func (c *Canvas) Reset() {
	c.i = 0
}

func (c *Canvas) Cleanup() {
	children := c.group.ChildNodes
	for c.i < len(children) {
		children[c.i].SetAttribute("style", "display: none;")
		c.i++
	}
}
