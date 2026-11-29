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
	"build.gradle": true, "build.gradle.kts": true, "build.sbt": true, "Package.swift": true, "Podfile": true, "Gemfile": true, "composer.json": true,
	"pubspec.yaml": true, "melos.yaml": true, "mix.exs": true, "deno.json": true, "deno.jsonc": true}

// suffixes are the extensions of the build files named by their project (.NET's, a podspec, a gemspec).
var suffixes = []string{".csproj", ".fsproj", ".vbproj", ".sln", ".slnx", ".podspec", ".gemspec"} //nolint:gochecknoglobals // fixed table

// Is reports whether the file at p is a build file: one of the names, a suffix, or an Xcode project's project.pbxproj or a
// workspace's contents.xcworkspacedata (not the one inside a project).
func Is(p string) bool {
	b := path.Base(p)
	return names[b] || slices.Contains(suffixes, path.Ext(b)) && len(b) > len(path.Ext(b)) || Xcode(p)
}

// Xcode reports whether the file at p is an Xcode project's project.pbxproj or a workspace's contents.xcworkspacedata.
func Xcode(p string) bool {
	d := path.Dir(p)
	switch path.Base(p) {
	case "project.pbxproj":
		return path.Ext(d) == ".xcodeproj"
	case "contents.xcworkspacedata":
		return path.Ext(d) == ".xcworkspace" && path.Ext(path.Dir(d)) != ".xcodeproj"
	}
	return false
}

// Dir is the directory of the module a build file at p belongs to: its own, or the one that holds the .xcodeproj or
// .xcworkspace it is in.
func Dir(p string) string {
	d := path.Dir(p)
	if x := path.Ext(d); x == ".xcodeproj" || x == ".xcworkspace" {
		return path.Dir(d)
	}
	return d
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
