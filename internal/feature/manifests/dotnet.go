package manifests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// .NET's build files are data: a solution (.sln's line format, .slnx's XML) lists projects, a project file (.csproj, .fsproj,
// .vbproj) declares its packages and the projects it references, Directory.Packages.props the central versions, and
// Directory.Build.props and global.json what the projects below them share.

var slnProject = regexp.MustCompile(`(?m)^Project\("\{[0-9A-Fa-f-]{1,40}\}"\)\s*=\s*"[^"\n]{0,200}"\s*,\s*"([^"\n]{1,400})"`)

// dotnetLanguages name a project's language by its file's extension.
var dotnetLanguages = map[string]string{".csproj": "C#", ".fsproj": "F#", ".vbproj": "Visual Basic"} //nolint:gochecknoglobals // fixed table

// slashes turns a Windows path into a slash path.
func slashes(p string) string { return strings.ReplaceAll(strings.TrimSpace(p), `\`, "/") }

// parseSolution reads a .sln or .slnx: the projects it lists are its members (their directories).
func parseSolution(b []byte, file string) Manifest {
	m := Manifest{Ecosystem: "nuget", BuildTool: "dotnet", Aggregator: true, Name: name(strings.TrimSuffix(path.Base(file), path.Ext(file)))}
	var paths []string
	if path.Ext(file) == ".slnx" {
		err := walkXML(b, func(at []xmlFrame) {
			if e := at[len(at)-1]; e.name == "Project" && e.attrs["Path"] != "" {
				paths = append(paths, e.attrs["Path"])
			}
		})
		if err != nil {
			m.Problems = append(m.Problems, xmlProblem(err))
			return m
		}
	} else {
		if !utf8.Valid(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))) {
			m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
			return m
		}
		for _, r := range slnProject.FindAllStringSubmatch(string(b), maxMembers) {
			paths = append(paths, r[1])
		}
	}
	for _, p := range paths {
		if dotnetLanguages[path.Ext(slashes(p))] != "" {
			m.Members = append(m.Members, slashes(p))
		}
	}
	m.Members = bounded(m.Members)
	return m
}

// parseProject reads a .csproj, .fsproj or .vbproj: its name (PackageId, else AssemblyName, else the file's), version, target
// frameworks, package references (a version from Directory.Packages.props when it has none, shared.go) and project references
// (links).
func parseProject(b []byte, file string) Manifest {
	m := Manifest{Ecosystem: "nuget", Language: dotnetLanguages[path.Ext(file)], BuildTool: "dotnet"}
	f := map[string]string{}
	var d deps
	err := walkXML(b, func(at []xmlFrame) {
		e := at[len(at)-1]
		switch {
		case len(at) == 3 && at[0].name == "Project" && at[1].name == "PropertyGroup":
			if f[e.name] == "" {
				f[e.name] = e.text
			}
		case len(at) == 4 && at[2].name == "PackageReference" && e.name == "Version":
			at[2].attrs["Version"] = e.text // the version as a child element
		case len(at) == 3 && at[1].name == "ItemGroup" && e.name == "PackageReference":
			d.add(e.attrs["Include"], cmpOr(e.attrs["Version"], e.attrs["VersionOverride"]), dotnetScope(e.attrs))
		case len(at) == 3 && at[1].name == "ItemGroup" && e.name == "ProjectReference" && e.attrs["Include"] != "":
			ref := slashes(e.attrs["Include"])
			m.Local = appendLocal(m.Local, strings.TrimSuffix(path.Base(ref), path.Ext(ref)), ref)
		}
	})
	if err != nil {
		m.Problems = append(m.Problems, xmlProblem(err))
		return m
	}
	m.Name = name(cmpOr(f["PackageId"], cmpOr(f["AssemblyName"], strings.TrimSuffix(path.Base(file), path.Ext(file)))))
	if !strings.Contains(f["Version"], "$(") {
		m.Version = version(f["Version"])
	}
	m.Toolchain = frameworks(cmpOr(f["TargetFramework"], f["TargetFrameworks"]))
	d.finish(&m)
	return m
}

// dotnetScope is a package reference's scope: dev when its assets stay private to the build (an analyser, a tool).
func dotnetScope(attrs map[string]string) string {
	if strings.EqualFold(attrs["PrivateAssets"], "all") {
		return "dev"
	}
	return "runtime"
}

// frameworks are the target frameworks of a TargetFramework(s) value as dotnet toolchains.
func frameworks(v string) []Toolchain {
	var out []Toolchain
	for _, fw := range strings.Split(v, ";") {
		if fw = version(fw); fw != "" && !strings.Contains(fw, "$(") && len(out) < 10 {
			out = append(out, Toolchain{Name: "dotnet", Version: fw})
		}
	}
	return out
}

// parseProps reads a Directory.Packages.props (the central versions: PackageVersion) or a Directory.Build.props (the target
// frameworks the projects below it share), a shared file.
func parseProps(b []byte) Manifest {
	m := Manifest{Ecosystem: "nuget", Shared: true, Versions: map[string]string{}}
	f := map[string]string{}
	err := walkXML(b, func(at []xmlFrame) {
		e := at[len(at)-1]
		switch {
		case len(at) == 3 && at[1].name == "ItemGroup" && e.name == "PackageVersion" && len(m.Versions) < maxDependencies:
			if n := name(e.attrs["Include"]); n != "" {
				m.Versions[n] = version(e.attrs["Version"])
			}
		case len(at) == 3 && at[1].name == "PropertyGroup":
			f[e.name] = cmpOr(f[e.name], e.text)
		}
	})
	if err != nil {
		m.Problems = append(m.Problems, xmlProblem(err))
		return m
	}
	m.Toolchain = frameworks(cmpOr(f["TargetFramework"], f["TargetFrameworks"]))
	return m
}

// parseGlobalJSON reads a global.json: the .NET SDK the projects below it build with, a shared file.
func parseGlobalJSON(b []byte) Manifest {
	m := Manifest{Ecosystem: "nuget", Shared: true}
	var g struct {
		SDK struct {
			Version string `json:"version"`
		} `json:"sdk"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &g); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	if v := version(g.SDK.Version); v != "" {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "dotnet-sdk", Version: v})
	}
	return m
}

// xmlFrame is an element being read: its name, attributes and text.
type xmlFrame struct {
	name  string
	attrs map[string]string
	text  string
}

// walkXML reads an XML document within the bounds of the POM reader and calls fn at the end of each element with the elements
// from the root to it; an element's frame may be changed by its children.
func walkXML(b []byte, fn func(at []xmlFrame)) error {
	d := xml.NewDecoder(bufio.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))))
	d.Strict = true
	d.CharsetReader = charsetReader
	var stack []xmlFrame
	var text strings.Builder
	for tokens := 0; ; tokens++ {
		if tokens > maxXMLTokens {
			return errBounds
		}
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch e := t.(type) {
		case xml.StartElement:
			if len(stack) == maxXMLDepth {
				return errBounds
			}
			f := xmlFrame{name: e.Name.Local, attrs: map[string]string{}}
			for _, a := range e.Attr {
				if len(f.attrs) < 50 {
					f.attrs[a.Name.Local] = capped(a.Value)
				}
			}
			stack = append(stack, f)
			text.Reset()
		case xml.CharData:
			if text.Len() < maxXMLText {
				text.Write(e[:min(len(e), maxXMLText-text.Len())])
			}
		case xml.EndElement:
			if len(stack) == 0 {
				return errBounds
			}
			stack[len(stack)-1].text = strings.TrimSpace(text.String())
			fn(stack)
			stack = stack[:len(stack)-1]
			text.Reset()
		}
	}
}

// capped keeps an attribute's value within the text bound.
func capped(v string) string {
	if len(v) > maxXMLText {
		return v[:maxXMLText]
	}
	return v
}

func xmlProblem(err error) snapshot.Problem {
	var se *xml.SyntaxError
	switch {
	case errors.As(err, &se):
		return problem(fmt.Sprintf("/line/%d", se.Line), "syntax", "%s", strings.TrimPrefix(err.Error(), "XML syntax error on line "))
	case errors.Is(err, errEncoding):
		return problem("", "encoding", "%s", err.Error())
	case errors.Is(err, errBounds):
		return problem("", "too-complex", "%s", err.Error())
	}
	return problem("", "syntax", "%s", err.Error())
}
