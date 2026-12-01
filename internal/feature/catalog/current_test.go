package catalog

import (
	"strconv"
	"testing"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// A descriptor an older parser read is read again at the start; the current one, or a repository without one, is not.
func TestDescriptorCurrent(t *testing.T) {
	cur := (&Catalog{}).DescriptorSpec().Current
	ok := func(parser int) store.Item {
		return store.Item{State: snapshot.StateOK, Payload: []byte(`{"parser":` + strconv.Itoa(parser) + `}`)}
	}
	if !cur(ok(descriptorParser)) || cur(ok(descriptorParser-1)) || !cur(store.Item{State: snapshot.StateNotFound}) {
		t.Errorf("current %v %v %v", cur(ok(descriptorParser)), cur(ok(descriptorParser-1)), cur(store.Item{State: snapshot.StateNotFound}))
	}
}
