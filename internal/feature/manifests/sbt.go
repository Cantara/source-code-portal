package manifests

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// sbt's build.sbt is a program; it is read as text with the forms of design/manifests.md only. One build.sbt defines the projects
// of the build, each in a directory of its own: the one at the build's directory is this manifest, the others are its Subs, each
// a manifest of its own at <dir>/build.sbt (collect, shared.go).

var (
	sbtProject  = regexp.MustCompile(`lazy\s+val\s+([A-Za-z_][A-Za-z0-9_]{0,100})\s*=\s*\(?\s*project\b(\s*(?:\.in\s*\(|in\s*\(?)\s*file\s*\(\s*"([^"\n]{0,200})"\s*\))?`)
	sbtSetting  = regexp.MustCompile(`(?m)(?:^|\.settings\s*\(|,)\s*(?:ThisBuild\s*/\s*)?(name|organization|version|scalaVersion)\s*:=\s*"([^"\n$]{1,200})"`)
	sbtThis     = regexp.MustCompile(`(?m)^\s*ThisBuild\s*/\s*(organization|version|scalaVersion)\s*:=\s*"([^"\n$]{1,200})"`)
	sbtList     = regexp.MustCompile(`\.(aggregate|dependsOn)\s*\(([^)]{0,1000})\)`)
	sbtDepends  = regexp.MustCompile(`libraryDependencies\s*(\+\+?=)`)
	sbtModule   = regexp.MustCompile(`"([^"\n$]{1,200})"\s*%%?%?\s*"([^"\n$]{1,200})"\s*%\s*(?:"([^"\n$]{1,100})"|([A-Za-z_][A-Za-z0-9_.]{0,100}))(?:\s*%\s*"?([A-Za-z]{1,20})"?)?`)
	sbtIdent    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,100}`)
	sbtSeqItems = regexp.MustCompile(`(?s)Seq\s*\((.*)\)`)
)

// sbtProj is one project a build.sbt defines.
type sbtProj struct {
	val, dir, body string
}

// parseSbt reads a build.sbt in dir.
func parseSbt(b []byte, dir string) Manifest {
	root := Manifest{Ecosystem: "sbt", Language: "Scala", BuildTool: "sbt"}
	if !utf8.Valid(b) {
		root.Problems = append(root.Problems, problem("", "encoding", "the file is not UTF-8"))
		return root
	}
	s := strip(b)
	defaults := map[string]string{}
	for _, r := range sbtThis.FindAllStringSubmatch(s, 10) {
		defaults[r[1]] = r[2]
	}
	var projs []sbtProj
	at := sbtProject.FindAllStringSubmatchIndex(s, maxMembers)
	for i, a := range at {
		end := len(s)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		p := sbtProj{val: s[a[2]:a[3]], dir: s[a[2]:a[3]], body: s[a[1]:end]} // project without in(...) is the directory of its name
		if a[4] >= 0 {
			p.dir = s[a[6]:a[7]]
		}
		p.dir = strings.TrimPrefix(path.Clean(p.dir), "./")
		if p.dir == "." {
			p.dir = ""
		}
		projs = append(projs, p)
	}
	outside := s
	for i := len(at) - 1; i >= 0; i-- {
		end := len(s)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		outside = outside[:at[i][0]] + outside[end:]
	}
	dirOfVal := map[string]string{}
	for _, p := range projs {
		dirOfVal[p.val] = path.Join(dir, p.dir)
	}
	rootAt := slices.IndexFunc(projs, func(p sbtProj) bool { return p.dir == "" })
	if rootAt >= 0 {
		sbtFill(&root, projs[rootAt].body, defaults, dir, dirOfVal)
	} else {
		sbtFill(&root, outside, defaults, dir, dirOfVal)
	}
	if rootAt < 0 || len(root.Members) == 0 && len(projs) > 1 && len(root.Dependencies) == 0 {
		for _, p := range projs { // a build without a root project, or whose root aggregates nothing, holds every project
			if p.dir != "" {
				root.Members = append(root.Members, p.dir)
			}
		}
	}
	root.Aggregator = len(root.Members) > 0 && len(root.Dependencies) == 0
	for _, p := range projs {
		if p.dir == "" || len(root.Subs) == maxMembers {
			continue
		}
		sub := Manifest{Path: path.Join(dir, p.dir, "build.sbt"), Ecosystem: "sbt", Language: "Scala", BuildTool: "sbt"}
		sbtFill(&sub, p.body, defaults, path.Join(dir, p.dir), dirOfVal)
		if sub.Name == "" {
			sub.Name = name(sbtName(defaults["organization"], p.val))
		}
		sub.Aggregator = len(sub.Members) > 0 && len(sub.Dependencies) == 0
		root.Subs = append(root.Subs, sub)
	}
	return root
}

func sbtName(org, n string) string {
	if org == "" {
		return n
	}
	return org + ":" + n
}

// sbtFill reads one project's settings (body) into m, in dir; dirOfVal maps the build's projects to their directories.
func sbtFill(m *Manifest, body string, defaults map[string]string, dir string, dirOfVal map[string]string) {
	f := map[string]string{}
	for k, v := range defaults {
		f[k] = v
	}
	for _, r := range sbtSetting.FindAllStringSubmatch(body, 20) {
		f[r[1]] = r[2]
	}
	if f["name"] != "" {
		m.Name = name(sbtName(f["organization"], f["name"]))
	}
	m.Version = version(f["version"])
	if v := version(f["scalaVersion"]); v != "" {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "scala", Version: v})
	}
	for _, r := range sbtList.FindAllStringSubmatch(body, 20) {
		for _, item := range strings.Split(r[2], ",") {
			id := sbtIdent.FindString(strings.TrimSpace(item))
			to, ok := dirOfVal[id]
			if !ok {
				m.Unresolved++
				continue
			}
			if r[1] == "aggregate" {
				m.Members = append(m.Members, relTo(dir, to))
			} else {
				m.Local = appendLocal(m.Local, id, relTo(dir, to))
			}
		}
	}
	m.Members = bounded(m.Members)
	var d deps
	for _, at := range sbtDepends.FindAllStringSubmatchIndex(body, maxDependencies) {
		rest := body[at[1]:]
		if end := strings.Index(rest, "\n\n"); end >= 0 {
			rest = rest[:end]
		}
		items := []string{rest}
		if body[at[2]:at[3]] == "++=" { // ++= Seq(a, b): each item
			if r := sbtSeqItems.FindStringSubmatch(rest); r != nil {
				items = splitTop(r[1])
			}
		} else if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			items = []string{rest[:nl]}
		}
		for _, item := range items {
			r := sbtModule.FindStringSubmatch(item)
			if r == nil || r[3] == "" {
				if strings.TrimSpace(item) != "" {
					m.Unresolved++
				}
				continue
			}
			scope := "runtime"
			if strings.EqualFold(r[5], "test") {
				scope = "test"
			}
			d.add(r[1]+":"+r[2], r[3], scope)
		}
	}
	d.finish(m)
}

// splitTop splits s at its commas outside parentheses.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}
