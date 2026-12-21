package nsort_test

import (
	"testing"

	"github.com/vibrantgio/seen/layer/internal/ordercheck"
	"github.com/vibrantgio/seen/layer/nsort"
)

func TestArtifact(t *testing.T) {
	ordercheck.Run(t, "nsort", nsort.NewLayerForScene)
}
