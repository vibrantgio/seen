package bvh

import "fmt"

// ParseFile, Parse and ParseReader return the Hierarchy as an untyped any,
// for compatibility with the pigeon-generated API.
func Load(path string) (Hierarchy, error) {
	res, err := ParseFile(path)
	if err != nil {
		return Hierarchy{}, err
	}
	h, ok := res.(Hierarchy)
	if !ok {
		return Hierarchy{}, fmt.Errorf("bvh: unexpected parse result of type %T", res)
	}
	return h, nil
}
