package bsort_test

import (
	"testing"

	"github.com/vibrantgio/seen/layer/bsort"
	"github.com/vibrantgio/seen/layer/internal/ordercheck"
)

func TestArtifact(t *testing.T) {
	ordercheck.Run(t, "bsort", bsort.NewLayerForScene)
}
