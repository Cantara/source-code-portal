package main

import (
	"github.com/cantara/source-code-portal/internal/feature/catalog"
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// withModuleHints hands what a repository's scp.yaml declares of its modules (the catalog reads it) to its modules (manifests
// applies it) each time the descriptor is published, live or at the warm start, so every reader of the modules sees it (MR8b,
// P-142). It reads nothing more from GitHub: the descriptor job already reads the file.
func withModuleHints(spec sync.Spec) sync.Spec {
	publish := spec.Publish
	spec.Publish = func(b *snapshot.Builder, it store.Item, fresh snapshot.Freshness) {
		publish(b, it, fresh)
		b.UpdateRepo(it.Repo, func(e *snapshot.RepoEntry) {
			d, _ := catalog.DescriptorOf(e)
			hs := make([]manifests.Hint, 0, len(d.Modules))
			for _, h := range d.Modules {
				hs = append(hs, manifests.Hint{Pattern: h.Pattern, Role: h.Role, Uses: h.Uses})
			}
			manifests.SetHints(e, hs, fresh)
		})
	}
	return spec
}
