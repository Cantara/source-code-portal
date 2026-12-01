package manifests

import (
	"encoding/json"
	"testing"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// A stored read by an older parser is read again at the start; one by this parser, or a repository without build files, is not.
func TestCurrent(t *testing.T) {
	at := func(parser int, state snapshot.State) store.Item {
		b, _ := json.Marshal(payload{Schema: payloadSchema, Parser: parser})
		return store.Item{State: state, Payload: b}
	}
	for _, tc := range []struct {
		it   store.Item
		want bool
	}{
		{at(parserVersion, snapshot.StateOK), true},
		{at(parserVersion-1, snapshot.StateOK), false},
		{store.Item{State: snapshot.StateOK, Payload: []byte(`{"schema":0}`)}, false},
		{at(parserVersion-1, snapshot.StateNoContent), true},
	} {
		if got := current(tc.it); got != tc.want {
			t.Errorf("%s %s: current %v, want %v", tc.it.State, tc.it.Payload, got, tc.want)
		}
	}
}
