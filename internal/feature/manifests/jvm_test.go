package manifests

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/cantara/source-code-portal/internal/platform/store"
)

// read runs the job over files and returns the manifests as published (collected) and the tree of modules.
func read(t *testing.T, files map[string]string) (map[string]Manifest, Modules) {
	t.Helper()
	_, p := run(t, New(map[string]GitHub{"gh": &repo{files: files}}), store.Item{})
	var raw []Manifest
	for _, r := range p.Records {
		raw = append(raw, r.Manifest)
	}
	ms, _ := collect(raw)
	out := map[string]Manifest{}
	for _, m := range ms {
		out[m.Path] = m
	}
	return out, p.Modules
}

// depsOf are a manifest's dependencies as "name version scope".
func depLines(m Manifest) []string {
	out := []string{}
	for _, d := range m.Dependencies {
		out = append(out, strings.Join(slices.DeleteFunc([]string{d.Name, d.Version, d.Scope}, func(s string) bool { return s == "" }), " "))
	}
	return out
}

func problemsOf(ms Modules, p string) []string {
	n, _ := ms.Node(p)
	return codes(n.Problems)
}

func TestGradle(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"settings.gradle.kts": `rootProject.name = "shop"
include("core", ":api")
include(":tools:cli")
project(":tools:cli").projectDir = file("cli")
includeBuild("build-logic")
include(modules) // a variable: not read
`,
		"build.gradle.kts": "plugins {\n    base\n}\n",
		"gradle/libs.versions.toml": `[versions]
jackson = "2.18.2"
[libraries]
jackson-databind = { module = "com.fasterxml.jackson.core:jackson-databind", version.ref = "jackson" }
slf4j = "org.slf4j:slf4j-api:2.0.16"
[plugins]
kotlin-jvm = { id = "org.jetbrains.kotlin.jvm", version = "2.1.0" }
`,
		"core/build.gradle.kts": `plugins {
    ` + "`java-library`" + `
}
group = "com.example"
version = "1.2.0"
java { toolchain { languageVersion = JavaLanguageVersion.of(21) } }
dependencies {
    api(libs.jackson.databind)
    implementation("com.google.guava:guava:33.4.0-jre")
    testImplementation(platform("org.junit:junit-bom:5.11.4"))
    testImplementation("org.junit.jupiter:junit-jupiter")
    implementation(libs.missing)
    implementation(files("lib/local.jar"))
}
`,
		"core/gradle.lockfile": "org.junit.jupiter:junit-jupiter:5.11.4=testCompileClasspath\nempty=\n",
		"api/build.gradle": `plugins {
    alias(libs.plugins.kotlin.jvm)
}
group = 'com.example'
dependencies {
    implementation project(':core')
    implementation group: 'org.slf4j', name: 'slf4j-api', version: '2.0.16'
    implementation libs.slf4j
    implementation "io.ktor:ktor-server-core:$ktorVersion"
    compileOnly someLibrary
    implementation(kotlin("stdlib"))
}
`,
		"cli/build.gradle":                     "apply plugin: 'application'\ndependencies {\n  implementation project(':api')\n}\n",
		"build-logic/settings.gradle.kts":      "include(\"conventions\")\n",
		"build-logic/conventions/build.gradle": "plugins { id 'groovy-gradle-plugin' }\n",
		"bom/build.gradle.kts":                 "plugins { `java-platform` }\n",
	})
	if d := cmp.Diff([]string{"org.junit:junit-bom 5.11.4 import",
		"com.fasterxml.jackson.core:jackson-databind 2.18.2 runtime", "com.google.guava:guava 33.4.0-jre runtime",
		"org.junit.jupiter:junit-jupiter 5.11.4 test",
	}, depLines(ms["core/build.gradle.kts"])); d != "" {
		t.Errorf("core (-want +got):\n%s", d)
	}
	core := ms["core/build.gradle.kts"]
	if core.Name != "com.example:core" || core.Version != "1.2.0" || core.Language != "Java" || core.Toolchain[0] != (Toolchain{"java", "21"}) {
		t.Errorf("core = %+v", core)
	}
	if api := ms["api/build.gradle"]; api.Language != "Kotlin" || !slices.Equal(depLines(api), []string{"io.ktor:ktor-server-core runtime",
		"org.jetbrains.kotlin:kotlin-stdlib runtime", "org.slf4j:slf4j-api 2.0.16 runtime"}) {
		t.Errorf("api = %s %v", api.Language, depLines(api))
	}
	if d := cmp.Diff([]node{
		{"core", "module", "", "", nil}, {"api", "module", "", "", nil}, {"cli", "module", "", "", nil},
		{"build-logic", "aggregator", "", "", []string{"build-logic/conventions"}}, {"build-logic/conventions", "module", "", "build-logic", nil},
		{"bom", "bom", "", "", nil},
	}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"api -> core build :core", "cli -> api build :api"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "core"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("core problems = %v", got)
	}
	if got := problemsOf(mods, "api"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("api problems = %v", got) // compileOnly someLibrary; a $version is kept without its version
	}
	if mods.Problems == nil || !slices.Contains(codes(mods.Problems), "module-unresolved: read as text: 1 dependency or member not resolved") {
		t.Errorf("the root's include(modules) = %v", codes(mods.Problems))
	}
}

func TestSbt(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"build.sbt": `ThisBuild / organization := "com.example"
ThisBuild / scalaVersion := "3.6.2"
val catsVersion = "2.12.0"

lazy val root = (project in file("."))
  .aggregate(core, api)
  .settings(name := "shop")

lazy val core = project.in(file("modules/core"))
  .settings(
    name := "shop-core",
    libraryDependencies ++= Seq(
      "org.typelevel" %% "cats-core" % catsVersion,
      "org.scalameta" %% "munit" % "1.0.3" % Test
    )
  )

lazy val api = (project in file("modules/api"))
  .dependsOn(core % "compile->compile;test->test")
  .settings(
    libraryDependencies += "org.http4s" %% "http4s-ember-server" % "0.23.30"
  )
`,
	})
	if d := cmp.Diff([]node{{"modules/core", "module", "", "", nil}, {"modules/api", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	core, api := ms["modules/core/build.sbt"], ms["modules/api/build.sbt"]
	if core.Name != "com.example:shop-core" || !slices.Equal(depLines(core), []string{"org.scalameta:munit 1.0.3 test"}) ||
		core.Toolchain[0] != (Toolchain{"scala", "3.6.2"}) {
		t.Errorf("core = %s %v %v", core.Name, depLines(core), core.Toolchain)
	}
	if api.Name != "com.example:api" || !slices.Equal(depLines(api), []string{"org.http4s:http4s-ember-server 0.23.30 runtime"}) {
		t.Errorf("api = %s %v", api.Name, depLines(api))
	}
	if d := cmp.Diff([]string{"modules/api -> modules/core build core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "modules/core"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("core problems = %v", got) // cats-core's version is a val
	}
}

func TestDotnet(t *testing.T) {
	for _, sln := range []struct{ file, text string }{
		{"Shop.sln", "Microsoft Visual Studio Solution File, Format Version 12.00\n" +
			"Project(\"{FAE04EC0-301F-11D3-BF4B-00C04F79EFBC}\") = \"Shop.Core\", \"src\\Shop.Core\\Shop.Core.csproj\", \"{11111111-1111-1111-1111-111111111111}\"\nEndProject\n" +
			"Project(\"{F2A71F9B-5D33-465A-A702-920D77279786}\") = \"Shop.Api\", \"src\\Shop.Api\\Shop.Api.fsproj\", \"{22222222-2222-2222-2222-222222222222}\"\nEndProject\n" +
			"Project(\"{2150E333-8FDC-42A3-9474-1A3956D46DE8}\") = \"Solution Items\", \"Solution Items\", \"{33333333-3333-3333-3333-333333333333}\"\nEndProject\n"},
		{"Shop.slnx", `<Solution><Folder Name="/src/"><Project Path="src/Shop.Core/Shop.Core.csproj" /><Project Path="src\Shop.Api\Shop.Api.fsproj" /></Folder></Solution>`},
	} {
		t.Run(sln.file, func(t *testing.T) {
			ms, mods := read(t, map[string]string{
				sln.file: sln.text,
				"Directory.Packages.props": `<Project><ItemGroup><PackageVersion Include="Serilog" Version="4.2.0" />` +
					`<PackageVersion Include="xunit" Version="2.9.3" /></ItemGroup></Project>`,
				"Directory.Build.props": `<Project><PropertyGroup><TargetFramework>net9.0</TargetFramework></PropertyGroup></Project>`,
				"global.json":           `{"sdk": {"version": "9.0.101"}}`,
				"src/Shop.Core/Shop.Core.csproj": "\xef\xbb\xbf" + `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup><TargetFrameworks>net8.0;net9.0</TargetFrameworks><PackageId>Example.Shop.Core</PackageId><Version>1.4.0</Version></PropertyGroup>
  <ItemGroup>
    <PackageReference Include="Serilog" />
    <PackageReference Include="Polly"><Version>8.5.0</Version></PackageReference>
    <PackageReference Include="StyleCop.Analyzers" Version="1.1.118" PrivateAssets="all" />
  </ItemGroup>
</Project>`,
				"src/Shop.Api/Shop.Api.fsproj": `<Project Sdk="Microsoft.NET.Sdk.Web">
  <ItemGroup><ProjectReference Include="..\Shop.Core\Shop.Core.csproj" /><PackageReference Include="xunit" /></ItemGroup>
</Project>`,
			})
			if d := cmp.Diff([]node{{"src/Shop.Core", "module", "", "", nil}, {"src/Shop.Api", "module", "", "", nil}}, nodes(mods)); d != "" {
				t.Errorf("modules (-want +got):\n%s", d)
			}
			core, api := ms["src/Shop.Core/Shop.Core.csproj"], ms["src/Shop.Api/Shop.Api.fsproj"]
			if core.Name != "Example.Shop.Core" || core.Version != "1.4.0" || core.Language != "C#" ||
				!slices.Equal(depLines(core), []string{"Polly 8.5.0 runtime", "Serilog 4.2.0 runtime", "StyleCop.Analyzers 1.1.118 dev"}) {
				t.Errorf("core = %s %s %s %v", core.Name, core.Version, core.Language, depLines(core))
			}
			if d := cmp.Diff([]Toolchain{{"dotnet", "net8.0"}, {"dotnet", "net9.0"}, {"dotnet-sdk", "9.0.101"}}, core.Toolchain); d != "" {
				t.Errorf("core toolchains (-want +got):\n%s", d)
			}
			if d := cmp.Diff([]Toolchain{{"dotnet", "net9.0"}, {"dotnet-sdk", "9.0.101"}}, api.Toolchain); d != "" {
				t.Errorf("api toolchains, from Directory.Build.props (-want +got):\n%s", d)
			}
			if api.Name != "Shop.Api" || api.Language != "F#" || !slices.Equal(depLines(api), []string{"xunit 2.9.3 runtime"}) {
				t.Errorf("api = %s %s %v", api.Name, api.Language, depLines(api))
			}
			if d := cmp.Diff([]string{"src/Shop.Api -> src/Shop.Core build Shop.Core"}, linksOf(mods)); d != "" {
				t.Errorf("links (-want +got):\n%s", d)
			}
		})
	}
}

// A dependency's exclusions are not the dependency (manifests-1); a camelCase catalog alias of a plugin resolves as Gradle's generated
// accessor does (manifests-2); a statement of a configuration the reader does not know is ignored, not unresolved (P-135, manifests-3).
func TestReadersKeepWhatIsWritten(t *testing.T) {
	ms, _ := read(t, map[string]string{
		"pom.xml": `<project><groupId>org.acme</groupId><artifactId>app</artifactId><version>1</version><dependencies>
<dependency><groupId>org.apache.hadoop</groupId><artifactId>hadoop-client</artifactId><version>3.3.6</version>
<exclusions><exclusion><groupId>log4j</groupId><artifactId>log4j</artifactId></exclusion></exclusions></dependency>
</dependencies></project>`,
		"kt/settings.gradle.kts": `rootProject.name = "kt"` + "\n",
		"kt/gradle/libs.versions.toml": `[libraries]
guavaCore = "com.google.guava:guava:33.0.0-jre"
[plugins]
kotlinJvm = { id = "org.jetbrains.kotlin.jvm", version = "2.1.0" }
`,
		"kt/build.gradle.kts": `plugins {
    alias(libs.plugins.kotlinJvm)
}
dependencies {
    implementation(libs.guavaCore)
    coreLibraryDesugaring("com.android.tools:desugar_jdk_libs:2.0.4")
    implementation("com.squareup.okhttp3:okhttp:4.12.0") {
        exclude(group = "org.jetbrains.kotlin")
    }
}
`,
	})
	if got := depLines(ms["pom.xml"]); !slices.Equal(got, []string{"org.apache.hadoop:hadoop-client 3.3.6 runtime"}) {
		t.Errorf("the POM's dependencies: %q", got)
	}
	kt := ms["kt/build.gradle.kts"]
	if kt.Language != "Kotlin" {
		t.Errorf("a camelCase plugin alias: language %q, plugins %q", kt.Language, kt.Plugins)
	}
	if kt.Unresolved != 0 {
		t.Errorf("unknown configurations counted unresolved: %d (%q)", kt.Unresolved, depLines(kt))
	}
}
