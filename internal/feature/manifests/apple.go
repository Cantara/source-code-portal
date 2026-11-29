package manifests

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

// Apple's build files: Swift Package Manager's Package.swift and CocoaPods' podspecs and Podfile are programs, read as text with the
// forms of design/manifests.md only; an Xcode project (project.pbxproj, the plist text format) and workspace
// (contents.xcworkspacedata, XML) and Podfile.lock (YAML) are data. An Xcode project's or workspace's module is the directory that
// holds the .xcodeproj or .xcworkspace (dirOf).

const maxLargeBytes = 2 << 20 // a project.pbxproj's and a lock file's bound

var (
	swiftTools     = regexp.MustCompile(`^//\s*swift-tools-version\s*:\s*([0-9.]{1,20})`)
	swiftName      = regexp.MustCompile(`Package\s*\(\s*name\s*:\s*"([^"\n]{1,200})"`)
	swiftPackage   = regexp.MustCompile(`\.package\s*\(`)
	swiftURL       = regexp.MustCompile(`url\s*:\s*"([^"\n]{1,400})"`)
	swiftPath      = regexp.MustCompile(`^\.package\s*\(\s*(?:name\s*:\s*"[^"\n]{0,200}"\s*,\s*)?path\s*:\s*"([^"\n]{1,400})"`)
	swiftFrom      = regexp.MustCompile(`(from|exact|branch|revision)\s*:\s*"([^"\n]{1,100})"`)
	swiftRange     = regexp.MustCompile(`"([^"\n]{1,50})"\s*\.\.(<|\.)\s*"([^"\n]{1,50})"`)
	pbxReference   = regexp.MustCompile(`isa\s*=\s*XC(?:Remote|Local)SwiftPackageReference;`)
	pbxField       = regexp.MustCompile(`(?m)^\s*(\w{1,60})\s*=\s*("(?:[^"\\\n]|\\.){0,400}"|[^;{\n]{1,400});`)
	pbxSetting     = regexp.MustCompile(`\b(SWIFT_VERSION|MARKETING_VERSION|IPHONEOS_DEPLOYMENT_TARGET|MACOSX_DEPLOYMENT_TARGET|TVOS_DEPLOYMENT_TARGET|WATCHOS_DEPLOYMENT_TARGET|XROS_DEPLOYMENT_TARGET)\s*=\s*"?([0-9.]{1,20})"?;`)
	pbxSwiftSource = regexp.MustCompile(`lastKnownFileType\s*=\s*sourcecode\.swift;`)
	pbxObjCSource  = regexp.MustCompile(`lastKnownFileType\s*=\s*sourcecode\.c\.objc;`)
	rubyName       = regexp.MustCompile(`\b\w{1,20}\.name\s*=\s*['"]([^'"\n]{1,200})['"]`)
	rubyVersion    = regexp.MustCompile(`\b\w{1,20}\.version\s*=\s*['"]([^'"\n]{1,100})['"]`)
	rubyDependency = regexp.MustCompile(`(?m)^\s*\w{1,20}\.dependency\s*\(?\s*['"]([^'"\n]{1,200})['"]\s*(?:,\s*['"]([^'"\n]{1,100})['"])?`)
	rubySwift      = regexp.MustCompile(`\b\w{1,20}\.swift_versions?\s*=\s*\[?\s*['"]([0-9.]{1,20})['"]`)
	rubyPlatform   = regexp.MustCompile(`(?m)(?:^\s*platform\s+|\.platform\s*=\s*|\.(ios|osx|macos|tvos|watchos)\.deployment_target\s*=\s*)(?::(\w{1,20})\s*,\s*)?['"]([0-9.]{1,20})['"]`)
	podLine        = regexp.MustCompile(`(?m)^\s*pod\s*\(?\s*(.*)$`)
	podName        = regexp.MustCompile(`^['"]([^'"\n]{1,200})['"]\s*(?:,\s*(.*))?$`)
	podPath        = regexp.MustCompile(`(?::path\s*=>|path:)\s*['"]([^'"\n]{1,400})['"]`)
	podVersion     = regexp.MustCompile(`^['"]([^'"\n]{1,100})['"]`)
)

// packageName is a Swift package's or Xcode package reference's name: its URL without the scheme and .git.
func packageName(u string) string {
	u = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(u), "/"), ".git")
	for _, scheme := range []string{"https://", "http://", "ssh://", "git@"} {
		u = strings.TrimPrefix(u, scheme)
	}
	return strings.Replace(u, ":", "/", 1)
}

// parsePackageSwift reads a Package.swift: the tools version, the package's name and its dependencies (.package(url:) with from,
// exact, a range, a branch or a revision; .package(path:) is a link).
func parsePackageSwift(b []byte) Manifest {
	m := Manifest{Ecosystem: "swift", Language: "Swift", BuildTool: "SwiftPM"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	first, _, _ := strings.Cut(string(b), "\n")
	if r := swiftTools.FindStringSubmatch(strings.TrimSpace(first)); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "swift", Version: version(r[1])})
	}
	s := strip(b)
	if r := swiftName.FindStringSubmatch(s); r != nil {
		m.Name = name(r[1])
	}
	var d deps
	for _, at := range swiftPackage.FindAllStringIndex(s, maxDependencies) {
		call := balanced(s[at[0]:], '(', ')')
		if r := swiftPath.FindStringSubmatch(call); r != nil {
			m.Local = appendLocal(m.Local, path.Base(r[1]), r[1])
			continue
		}
		u := swiftURL.FindStringSubmatch(call)
		if u == nil {
			m.Unresolved++
			continue
		}
		v := ""
		if r := swiftRange.FindStringSubmatch(call); r != nil {
			v = r[1] + ".." + r[2] + r[3]
		} else if r := swiftFrom.FindStringSubmatch(call); r != nil {
			v = r[2]
			if r[1] == "exact" {
				v = "=" + v
			}
		}
		d.add(packageName(u[1]), v, "runtime")
	}
	d.finish(&m)
	return m
}

// balanced is the start of s up to the bracket that closes its first open one, bounded.
func balanced(s string, open, closing byte) string {
	depth := 0
	for i := 0; i < len(s) && i < maxXMLText; i++ {
		switch s[i] {
		case open:
			depth++
		case closing:
			if depth--; depth == 0 {
				return s[:i+1]
			}
		}
	}
	return s[:min(len(s), maxXMLText)]
}

// parsePbxproj reads an Xcode project in the X.xcodeproj at file: its name, language (Swift, else Objective-C when its sources
// are), version (MARKETING_VERSION), toolchains (SWIFT_VERSION and the deployment targets, the first of each) and its Swift package
// references (a remote one a dependency, a local one a link, from the directory that holds the .xcodeproj).
func parsePbxproj(b []byte, file string) Manifest {
	proj := path.Dir(file)
	m := Manifest{Ecosystem: "xcode", Language: "Swift", BuildTool: "Xcode", Name: name(strings.TrimSuffix(path.Base(proj), ".xcodeproj"))}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := string(b)
	if !pbxSwiftSource.MatchString(s) && pbxObjCSource.MatchString(s) {
		m.Language = "Objective-C"
	}
	seen := map[string]bool{}
	for _, r := range pbxSetting.FindAllStringSubmatch(s, 200) {
		if seen[r[1]] {
			continue
		}
		seen[r[1]] = true
		switch r[1] {
		case "MARKETING_VERSION":
			m.Version = version(r[2])
		case "SWIFT_VERSION":
			m.Toolchain = append(m.Toolchain, Toolchain{Name: "swift", Version: version(r[2])})
		default:
			platform := strings.ToLower(strings.TrimSuffix(r[1], "_DEPLOYMENT_TARGET"))
			m.Toolchain = append(m.Toolchain, Toolchain{Name: strings.NewReplacer("iphoneos", "ios", "macosx", "macos", "xros", "visionos").Replace(platform),
				Version: version(r[2])})
		}
	}
	var d deps
	for _, at := range pbxReference.FindAllStringIndex(s, maxDependencies) { // only the package references' objects are read
		start := strings.LastIndex(s[:at[0]], "= {")
		if start < 0 {
			continue
		}
		obj := balanced(s[start+2:], '{', '}')
		f := pbxFields(obj)
		switch f["isa"] {
		case "XCRemoteSwiftPackageReference":
			if f["repositoryURL"] != "" {
				d.add(packageName(f["repositoryURL"]), pbxRequirement(obj), "runtime")
			}
		case "XCLocalSwiftPackageReference":
			if f["relativePath"] != "" {
				m.Local = appendLocal(m.Local, path.Base(f["relativePath"]), f["relativePath"])
			}
		}
	}
	d.finish(&m)
	return m
}

// pbxFields are an object's fields at its top level, strings unquoted.
func pbxFields(obj string) map[string]string {
	out := map[string]string{}
	depth := 0
	var top strings.Builder
	for i := 0; i < len(obj); i++ { // the text at depth 1, nested dictionaries left out
		switch obj[i] {
		case '{':
			depth++
			continue
		case '}':
			depth--
			continue
		}
		if depth == 1 {
			top.WriteByte(obj[i])
		}
	}
	for _, r := range pbxField.FindAllStringSubmatch(top.String(), 100) {
		out[r[1]] = strings.Trim(strings.TrimSpace(r[2]), `"`)
	}
	return out
}

// pbxRequirement is a remote package reference's requirement as a version: "^1.2.0" up to the next major, "~1.2.0" up to the next
// minor, "=1.2.0" exact, a range, a branch or a revision.
func pbxRequirement(obj string) string {
	at := strings.Index(obj, "requirement")
	if at < 0 {
		return ""
	}
	rest := obj[at:]
	if i := strings.IndexByte(rest, '{'); i >= 0 {
		rest = rest[i:]
	}
	f := pbxFields(balanced(rest, '{', '}'))
	switch f["kind"] {
	case "upToNextMajorVersion":
		return "^" + f["minimumVersion"]
	case "upToNextMinorVersion":
		return "~" + f["minimumVersion"]
	case "exactVersion":
		return "=" + f["version"]
	case "versionRange":
		return f["minimumVersion"] + "..<" + f["maximumVersion"]
	case "branch":
		return f["branch"]
	case "revision":
		return f["revision"]
	}
	return ""
}

// parseWorkspace reads an Xcode workspace's contents.xcworkspacedata: the projects it refers to are its members.
func parseWorkspace(b []byte, file string) Manifest {
	ws := path.Dir(file)
	m := Manifest{Ecosystem: "xcode", BuildTool: "Xcode", Aggregator: true, Name: name(strings.TrimSuffix(path.Base(ws), ".xcworkspace"))}
	err := walkXML(b, func(at []xmlFrame) {
		e := at[len(at)-1]
		if e.name != "FileRef" {
			return
		}
		kind, loc, ok := strings.Cut(e.attrs["location"], ":")
		if ok && (kind == "group" || kind == "container") && strings.HasSuffix(loc, ".xcodeproj") {
			m.Members = append(m.Members, loc)
		}
	})
	if err != nil {
		m.Problems = append(m.Problems, xmlProblem(err))
	}
	m.Members = bounded(m.Members)
	m.Aggregator = len(m.Members) > 0
	return m
}

// parsePodspec reads a podspec: the pod's name, version, dependencies, Swift version and platforms; Swift when it names a Swift
// version, else Objective-C.
func parsePodspec(b []byte) Manifest {
	m := Manifest{Ecosystem: "cocoapods", Language: "Objective-C", BuildTool: "CocoaPods"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b)
	if r := rubyName.FindStringSubmatch(s); r != nil {
		m.Name = name(r[1])
	}
	if r := rubyVersion.FindStringSubmatch(s); r != nil {
		m.Version = version(r[1])
	}
	if r := rubySwift.FindStringSubmatch(s); r != nil {
		m.Language = "Swift"
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "swift", Version: version(r[1])})
	}
	m.Toolchain = append(m.Toolchain, platforms(s)...)
	var d deps
	for _, r := range rubyDependency.FindAllStringSubmatch(s, maxDependencies) {
		d.add(r[1], r[2], "runtime")
	}
	d.finish(&m)
	return m
}

// platforms are the platforms and their versions a podspec or Podfile names, the first of each.
func platforms(s string) []Toolchain {
	var out []Toolchain
	for _, r := range rubyPlatform.FindAllStringSubmatch(s, 10) {
		p := cmpOr(r[1], cmpOr(r[2], "ios"))
		p = strings.NewReplacer("osx", "macos").Replace(p)
		if !slices.ContainsFunc(out, func(t Toolchain) bool { return t.Name == p }) {
			out = append(out, Toolchain{Name: p, Version: version(r[3])})
		}
	}
	return out
}

// parsePodfile reads a Podfile: the platform and each pod with its requirement; a pod with a path is a link.
func parsePodfile(b []byte) Manifest {
	m := Manifest{Ecosystem: "cocoapods", BuildTool: "CocoaPods"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b)
	m.Toolchain = platforms(s)
	var d deps
	for _, line := range podLine.FindAllStringSubmatch(s, maxDependencies) {
		r := podName.FindStringSubmatch(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line[1]), ")")))
		if r == nil {
			m.Unresolved++
			continue
		}
		if p := podPath.FindStringSubmatch(r[2]); p != nil {
			m.Local = appendLocal(m.Local, r[1], p[1])
			continue
		}
		v := ""
		if q := podVersion.FindStringSubmatch(strings.TrimSpace(r[2])); q != nil {
			v = q[1]
		}
		d.add(r[1], v, "runtime")
	}
	d.finish(&m)
	return m
}

// stripRuby removes a Ruby file's comments (# to the end of a line outside a string).
func stripRuby(b []byte) string {
	var out strings.Builder
	for _, line := range strings.Split(string(b), "\n") {
		quote := byte(0)
		cut := len(line)
		for i := 0; i < len(line); i++ {
			switch c := line[i]; {
			case quote != 0 && c == quote:
				quote = 0
			case quote == 0 && (c == '\'' || c == '"'):
				quote = c
			case quote == 0 && c == '#':
				cut = i
				i = len(line)
			}
		}
		out.WriteString(line[:cut])
		out.WriteByte('\n')
	}
	return out.String()
}

// parsePodfileLock reads a Podfile.lock: each pod's locked version, a shared file for the Podfile beside it.
func parsePodfileLock(b []byte) Manifest {
	m := Manifest{Ecosystem: "cocoapods", Shared: true, Versions: map[string]string{}}
	var lock struct {
		Pods []any `yaml:"PODS"`
	}
	if err := yaml.Unmarshal(b, &lock); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	for _, p := range lock.Pods {
		entry, _ := p.(string)
		if mp, ok := p.(map[string]any); ok {
			for k := range mp {
				entry = k
			}
		}
		n, v, ok := strings.Cut(entry, " (")
		if ok && len(m.Versions) < maxDependencies {
			m.Versions[name(n)] = version(strings.TrimSuffix(v, ")"))
		}
	}
	return m
}
