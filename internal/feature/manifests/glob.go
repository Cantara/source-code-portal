package manifests

import (
	"path"
	"strings"
)

// member is a member pattern resolved against the directory of the file that lists it: a clean path from the repository's root,
// or "" when it leaves the repository. A pattern that names a build file (a Maven module's pom.xml) stands for its directory.
func member(dir, pattern string) string {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" || strings.HasPrefix(pattern, "/") {
		return ""
	}
	if base := path.Base(pattern); strings.HasSuffix(base, ".xml") || strings.HasSuffix(base, ".toml") || strings.HasSuffix(base, ".json") ||
		buildSuffixes[path.Ext(base)] != "" || strings.HasSuffix(base, ".xcodeproj") {
		pattern = path.Dir(pattern)
	}
	p := path.Clean(path.Join(dir, strings.TrimSuffix(pattern, "/")))
	if p == ".." || strings.HasPrefix(p, "../") {
		return ""
	}
	if p == "." {
		return ""
	}
	return p
}

// literal reports whether a pattern names one directory, no wildcard in it.
func literal(pattern string) bool { return !strings.ContainsAny(pattern, "*?[") }

// globMatch reports whether the directory p matches pattern, both clean paths from the root: * and ? match within one segment,
// ** any number of segments (none included). It runs in the product of the two lengths, whatever the pattern holds.
func globMatch(pattern, p string) bool {
	pat, segs := strings.Split(pattern, "/"), strings.Split(p, "/")
	// ok[j] after row i: pat[i:] matches segs[j:].
	next := make([]bool, len(segs)+1)
	next[len(segs)] = true
	for i := len(pat) - 1; i >= 0; i-- {
		cur := make([]bool, len(segs)+1)
		for j := len(segs); j >= 0; j-- {
			switch {
			case pat[i] == "**":
				cur[j] = next[j] || (j < len(segs) && cur[j+1])
			case j < len(segs):
				ok, err := path.Match(pat[i], segs[j])
				cur[j] = err == nil && ok && next[j+1]
			}
		}
		next = cur
	}
	return next[0]
}
