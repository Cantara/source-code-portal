package manifests

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Gradle's build files are programs; they are read as text with the forms of design/manifests.md only, never run. A dependency
// written another way (a variable, a function, a loop) is counted in Unresolved, never guessed.

var (
	gradleRootName   = regexp.MustCompile(`rootProject\.name\s*=\s*["']([^"'\n]{1,200})["']`)
	gradleInclude    = regexp.MustCompile(`(?m)^\s*include\b`)
	gradleQuoted     = regexp.MustCompile(`["']([^"'\n$]{1,200})["']`)
	gradleProjectDir = regexp.MustCompile(`project\(\s*["']:?([^"'\n]{1,200})["']\s*\)\.projectDir\s*=\s*(?:new\s+)?(?:file|File)\(\s*(?:rootDir\s*,\s*)?["']([^"'\n]{1,200})["']`)
	gradleIncludeBld = regexp.MustCompile(`\bincludeBuild\s*\(?\s*["']([^"'\n]{1,200})["']`)
	gradleGroupLine  = regexp.MustCompile(`(?m)^\s*group\s*=\s*["']([^"'\n$]{1,200})["']`)
	gradleVersion    = regexp.MustCompile(`(?m)^\s*version\s*=\s*["']([^"'\n$]{1,100})["']`)
	gradleToolchain  = regexp.MustCompile(`languageVersion\s*(?:=|\.set\s*\()\s*JavaLanguageVersion\.of\(\s*(\d{1,3})`)
	gradleSourceComp = regexp.MustCompile(`sourceCompatibility\s*=\s*(?:JavaVersion\.VERSION_|["']?)(\d{1,3}(?:[._]\d{1,2})?)`)
	gradleApplyPlug  = regexp.MustCompile(`apply\s+plugin\s*:\s*["']([^"'\n]{1,200})["']`)
	gradlePluginID   = regexp.MustCompile(`\bid\s*\(?\s*["']([^"'\n]{1,200})["']`)
	gradleKotlinPlug = regexp.MustCompile(`\bkotlin\s*\(\s*["']([^"'\n]{1,100})["']\s*\)`)
	gradleAliasPlug  = regexp.MustCompile(`\balias\s*\(\s*(libs\.plugins\.[A-Za-z0-9_.-]{1,200})\s*\)`)
	gradleBarePlug   = regexp.MustCompile("(?m)^\\s*(?:`([a-z][a-z-]{0,60})`|(java|java-library|java-platform|application|groovy|scala|kotlin-dsl))\\s*$")
	gradleConfigs    = regexp.MustCompile(`^\s*([A-Za-z]{1,40})\s*(\(?)\s*(.*?)\s*$`)
	gradleNamed      = regexp.MustCompile(`(group|name|version)\s*[:=]\s*["']([^"'\n$]{1,200})["']`)
	gradleProjectRef = regexp.MustCompile(`^project\s*\(\s*(?:path\s*[:=]\s*)?["']:?([^"'\n]{1,200})["']\s*\)$`)
)

// gradleScopes are the configurations read in a dependencies block and their scopes.
var gradleScopes = map[string]string{ //nolint:gochecknoglobals // fixed table
	"implementation": "runtime", "api": "runtime", "compile": "runtime", "runtimeOnly": "runtime", "compileOnly": "provided",
	"compileOnlyApi": "provided", "testImplementation": "test", "testCompileOnly": "test", "testRuntimeOnly": "test", "testCompile": "test",
	"androidTestImplementation": "test", "testFixturesImplementation": "test", "annotationProcessor": "tool", "kapt": "tool", "ksp": "tool",
	"kaptTest": "test", "kspTest": "test", "debugImplementation": "dev", "classpath": "tool"}

// gradleLanguages name a module's language by its plugins, the first that matches.
var gradleLanguages = []struct{ prefix, language string }{ //nolint:gochecknoglobals // fixed table
	{"org.jetbrains.kotlin", "Kotlin"}, {"kotlin", "Kotlin"}, {"groovy", "Groovy"}, {"scala", "Scala"}, {"java", "Java"},
	{"application", "Java"}, {"com.android.", "Java"}}

// strip removes the comments of a C-like program (// to the end of the line, /* */), strings kept, at most maxFileBytes.
func strip(b []byte) string {
	var out strings.Builder
	s := string(b)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(s) && s[j] != c && s[j] != '\n' {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			end := min(j+1, len(s))
			out.WriteString(s[i:end])
			i = end - 1
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			i--
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				return out.String()
			}
			i += end + 3
			out.WriteByte(' ')
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// blocks are the bodies of the blocks named name (name { ... }) outside the blocks skip names, in order.
func blocks(s, name string, skip ...string) []string {
	for _, k := range skip {
		for _, b := range blockSpans(s, k) {
			s = s[:b[0]] + strings.Repeat(" ", b[1]-b[0]) + s[b[1]:]
		}
	}
	var out []string
	for _, b := range blockSpans(s, name) {
		out = append(out, s[b[2]:b[3]])
	}
	return out
}

// blockSpans are the spans of each block named name: its start, its end after the closing brace, and its body's start and end (the
// end of the text when the block is not closed).
func blockSpans(s, name string) [][4]int {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\s*\{`)
	var out [][4]int
	for _, at := range re.FindAllStringIndex(s, -1) {
		if len(out) > 0 && at[0] < out[len(out)-1][1] {
			continue // inside the last one
		}
		depth, end := 0, -1
		for j := at[1] - 1; j < len(s) && end < 0; j++ {
			switch s[j] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					end = j + 1
				}
			}
		}
		body := end - 1
		if end < 0 {
			end, body = len(s), len(s)
		}
		out = append(out, [4]int{at[0], end, at[1], body})
	}
	return out
}

// statements cuts a block's body into its statements: lines, joined while a parenthesis is open.
func statements(body string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	for _, line := range strings.Split(body, "\n") {
		cur.WriteString(strings.TrimSpace(line))
		depth += strings.Count(line, "(") - strings.Count(line, ")")
		if depth > 0 && cur.Len() < maxXMLText {
			cur.WriteByte(' ')
			continue
		}
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, s)
		}
		cur.Reset()
		depth = 0
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out
}

// parseGradleSettings reads a settings.gradle(.kts): the root project's name, the projects it includes (":b:c" is b/c, or the
// directory a projectDir line gives it) and the builds it includes, all members.
func parseGradleSettings(b []byte) Manifest {
	m := Manifest{Ecosystem: "gradle", BuildTool: "Gradle", Aggregator: true}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := strip(b)
	if r := gradleRootName.FindStringSubmatch(s); r != nil {
		m.Name = name(r[1])
	}
	dirs := map[string]string{}
	for _, r := range gradleProjectDir.FindAllStringSubmatch(s, maxMembers) {
		dirs[strings.ReplaceAll(strings.TrimPrefix(r[1], ":"), ":", "/")] = r[2]
	}
	for _, st := range statements(s) {
		if !gradleInclude.MatchString(st) {
			continue
		}
		names := gradleQuoted.FindAllStringSubmatch(st, maxMembers)
		if len(names) == 0 {
			m.Unresolved++
		}
		for _, n := range names {
			p := strings.ReplaceAll(strings.TrimPrefix(n[1], ":"), ":", "/")
			m.Members = append(m.Members, cmpOr(dirs[p], p))
		}
	}
	for _, r := range gradleIncludeBld.FindAllStringSubmatch(s, maxMembers) {
		m.Members = append(m.Members, r[1])
	}
	m.Members = bounded(m.Members)
	return m
}

// parseGradleBuild reads a build.gradle(.kts) in dir: its plugins (the language, a BOM), group and version, the Java toolchain and
// the dependencies of its dependencies blocks (buildscript's left out). root is the directory of the build's settings file, where
// project(":x") paths start; ":x" is a link.
func parseGradleBuild(b []byte, dir, root string) Manifest {
	m := Manifest{Ecosystem: "gradle", BuildTool: "Gradle"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := strip(b)
	top := strings.Join(blocks(s, "plugins"), "\n")
	for _, re := range []*regexp.Regexp{gradlePluginID, gradleKotlinPlug, gradleAliasPlug} {
		for _, r := range re.FindAllStringSubmatch(top, maxMembers) {
			p := r[1]
			if re == gradleKotlinPlug {
				p = "org.jetbrains.kotlin." + p
			}
			m.Plugins = append(m.Plugins, p)
		}
	}
	for _, r := range gradleBarePlug.FindAllStringSubmatch(top, maxMembers) {
		m.Plugins = append(m.Plugins, cmpOr(r[1], r[2]))
	}
	for _, r := range gradleApplyPlug.FindAllStringSubmatch(s, maxMembers) {
		m.Plugins = append(m.Plugins, r[1])
	}
	m.Plugins = bounded(m.Plugins)
	if r := gradleGroupLine.FindStringSubmatch(s); r != nil {
		m.Group = name(r[1])
	}
	if r := gradleVersion.FindStringSubmatch(s); r != nil {
		m.Version = version(r[1])
	}
	if r := gradleToolchain.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "java", Version: r[1]})
	} else if r := gradleSourceComp.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "java", Version: strings.ReplaceAll(r[1], "_", ".")})
	}
	if dir != "" && m.Group != "" {
		m.Name = name(m.Group + ":" + path.Base(dir))
	}
	var d deps
	for _, body := range blocks(s, "dependencies", "buildscript", "subprojects", "allprojects") {
		for _, st := range statements(body) {
			gradleDependency(&m, &d, st, dir, root)
		}
	}
	d.finish(&m)
	gradleKind(&m)
	return m
}

// gradleDependency reads one statement of a dependencies block.
func gradleDependency(m *Manifest, d *deps, st, dir, root string) {
	r := gradleConfigs.FindStringSubmatch(st)
	if r == nil {
		return
	}
	scope, ok := gradleScopes[r[1]]
	if !ok {
		return // a configuration of its own, or a statement that is no dependency: ignored (P-135)
	}
	arg := strings.TrimSpace(r[3])
	if r[2] == "(" {
		arg = strings.TrimSpace(strings.TrimSuffix(arg, ")"))
	}
	if i := strings.Index(arg, "{"); i >= 0 { // a closure configuring the dependency (exclusions) is not its coordinates
		arg = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(arg[:i]), ")"))
	}
	for _, wrap := range []string{"platform(", "enforcedPlatform("} {
		if inner, ok := strings.CutPrefix(arg, wrap); ok {
			arg, scope = strings.TrimSpace(strings.TrimSuffix(inner, ")")), "import"
		}
	}
	switch {
	case strings.HasPrefix(arg, "files(") || strings.HasPrefix(arg, "fileTree(") || strings.HasPrefix(arg, "gradleApi(") ||
		strings.HasPrefix(arg, "localGroovy("):
		return // files of the build, no dependency
	case gradleProjectRef.MatchString(arg):
		p := strings.ReplaceAll(strings.TrimPrefix(gradleProjectRef.FindStringSubmatch(arg)[1], ":"), ":", "/")
		m.Local = appendLocal(m.Local, ":"+strings.ReplaceAll(p, "/", ":"), relTo(dir, path.Join(root, p)))
	case strings.HasPrefix(arg, "libs."):
		d.add(strings.TrimRight(arg, ")"), "", scope) // resolved through the version catalog (shared.go)
	case strings.HasPrefix(arg, `kotlin("`) || strings.HasPrefix(arg, `kotlin('`):
		if q := gradleQuoted.FindStringSubmatch(arg); q != nil {
			d.add("org.jetbrains.kotlin:kotlin-"+q[1], "", scope)
		}
	case gradleNamed.MatchString(arg):
		f := map[string]string{}
		for _, n := range gradleNamed.FindAllStringSubmatch(arg, 3) {
			f[n[1]] = n[2]
		}
		if f["group"] == "" || f["name"] == "" {
			m.Unresolved++
			return
		}
		d.add(f["group"]+":"+f["name"], f["version"], scope)
	case (strings.HasPrefix(arg, `"`) || strings.HasPrefix(arg, `'`)) && strings.Count(arg, ":") >= 1:
		coords := strings.Trim(arg, `"'`)
		parts := strings.SplitN(coords, ":", 4)
		if len(parts) < 2 || strings.ContainsAny(parts[0]+parts[1], "$ ") {
			m.Unresolved++
			return
		}
		v := ""
		if len(parts) > 2 && !strings.Contains(parts[2], "$") {
			v = parts[2]
		}
		d.add(parts[0]+":"+parts[1], v, scope)
	default:
		m.Unresolved++
	}
}

// gradleKind sets a Gradle build's language from its plugins (Java by default for a build with dependencies), a java-platform
// build as a BOM, and a build with no plugin that gives a language and no dependency as an aggregator.
func gradleKind(m *Manifest) {
	m.Language = ""
	for _, l := range gradleLanguages {
		if slices.ContainsFunc(m.Plugins, func(p string) bool { return strings.HasPrefix(p, l.prefix) }) {
			m.Language = l.language
			break
		}
	}
	m.BOM = slices.Contains(m.Plugins, "java-platform")
	if m.BOM {
		m.Language = "Java"
	}
	if m.Language == "" && (len(m.Dependencies) > 0 || len(m.Local) > 0) {
		m.Language = "Java"
	}
	m.Aggregator = m.Language == ""
}

// relTo is the path of to relative to the directory from, both clean paths from the root ("" the root).
func relTo(from, to string) string {
	f, t := split(from), split(to)
	i := 0
	for i < len(f) && i < len(t) && f[i] == t[i] {
		i++
	}
	parts := make([]string, 0, len(f)-i+len(t)-i)
	for range f[i:] {
		parts = append(parts, "..")
	}
	parts = append(parts, t[i:]...)
	if len(parts) == 0 {
		return "."
	}
	return strings.Join(parts, "/")
}

func split(p string) []string {
	if p == "" || p == "." {
		return nil
	}
	return strings.Split(p, "/")
}

// gradleRoot is the directory of the settings file nearest above dir (dir itself included): where a build's project paths start.
func gradleRoot(dir string, paths map[string]bool) string {
	for d := dir; ; d = dirOf(d) {
		if paths[path.Join(d, "settings.gradle")] || paths[path.Join(d, "settings.gradle.kts")] {
			return d
		}
		if d == "" {
			return ""
		}
	}
}
