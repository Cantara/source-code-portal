// Package buildfile names the build files a module is made of: the features that look for modules (manifests) and for what sits
// beside them (a module's README in docs) agree on them here.
package buildfile

import (
	"path"
	"slices"
)

// names are the base names of the build files read.
var names = map[string]bool{"go.mod": true, "go.work": true, "package.json": true, "pnpm-workspace.yaml": true, "lerna.json": true, //nolint:gochecknoglobals // fixed table
	"project.json": true, "pom.xml": true, "Cargo.toml": true, "pyproject.toml": true, "settings.gradle": true, "settings.gradle.kts": true,
	"build.gradle": true, "build.gradle.kts": true, "build.sbt": true}

// suffixes are the extensions of the build files named by their project (.NET's).
var suffixes = []string{".csproj", ".fsproj", ".vbproj", ".sln", ".slnx"} //nolint:gochecknoglobals // fixed table

// Is reports whether the file at p is a build file.
func Is(p string) bool {
	b := path.Base(p)
	return names[b] || slices.Contains(suffixes, path.Ext(b)) && len(b) > len(path.Ext(b))
}

// Names are the base names of the build files.
func Names() []string {
	out := make([]string, 0, len(names))
	for n := range names {
		out = append(out, n)
	}
	return out
}

// Suffixes are the extensions of the build files named by their project.
func Suffixes() []string { return slices.Clone(suffixes) }
