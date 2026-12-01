package docs

import (
	"encoding/json"
	"testing"

	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// Documents an older pipeline or policy rendered are rendered again at the start; the current ones are not.
func TestCurrent(t *testing.T) {
	at := func(pipeline, policy int) store.Item {
		b, _ := json.Marshal(payload{Schema: payloadSchema, Pipeline: pipeline, Policy: policy})
		return store.Item{State: snapshot.StateOK, Payload: b}
	}
	if !current(at(pipelineVersion, safehtml.PolicyVersion)) {
		t.Error("the current pipeline's documents are read again")
	}
	if current(at(pipelineVersion-1, safehtml.PolicyVersion)) || current(at(pipelineVersion, safehtml.PolicyVersion-1)) {
		t.Error("an older pipeline's or policy's documents wait for their TTL")
	}
	if !current(store.Item{State: snapshot.StateNotFound}) {
		t.Error("a repository without documents is read again at the start")
	}
}
