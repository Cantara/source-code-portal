package manifests

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRuby(t *testing.T) {
	ms, mods := read(t, map[string]string{
		".ruby-version": "ruby-3.3.6\n",
		"Gemfile": `source "https://rubygems.org"
ruby "3.3.6"

gemspec path: "gems/core"
gem "rails", "~> 8.0", ">= 8.0.1"
gem "web", path: "gems/web"
gem "pg"
group :development, :test do
  gem "rspec-rails", "~> 7.1"
end
gem ENV.fetch("ADAPTER")
`,
		"Gemfile.lock": "GEM\n  remote: https://rubygems.org/\n  specs:\n    pg (1.5.9)\n    rails (8.0.1)\n      actionpack (= 8.0.1)\n\nBUNDLED WITH\n   2.6.2\n",
		"gems/core/core.gemspec": `require_relative "lib/shop_core/version"

Gem::Specification.new do |spec|
  spec.name = "shop_core"
  spec.version = ShopCore::VERSION
  spec.required_ruby_version = ">= 3.1"
  spec.add_dependency "activesupport", ">= 7.1", "< 9"
  spec.add_development_dependency "rake", "~> 13.0"
  spec.add_dependency OTHER_GEM
end
`,
		"gems/core/lib/shop_core/version.rb": "module ShopCore\n  VERSION = \"0.4.2\"\nend\n",
		"gems/web/web.gemspec":               "Gem::Specification.new do |s|\n  s.name = 'web'\n  s.version = '1.0.0'\n  s.add_runtime_dependency 'shop_core'\nend\n",
	})
	gf := ms["Gemfile"]
	if d := cmp.Diff([]string{"pg 1.5.9 runtime", "rails ~> 8.0, >= 8.0.1 runtime", "rspec-rails ~> 7.1 dev"}, depLines(gf)); d != "" {
		t.Errorf("Gemfile (-want +got):\n%s", d)
	}
	core := ms["gems/core/core.gemspec"]
	if core.Name != "shop_core" || core.Version != "0.4.2" || core.Toolchain[0] != (Toolchain{"ruby", ">= 3.1"}) ||
		!slices.Equal(depLines(core), []string{"activesupport >= 7.1, < 9 runtime", "rake ~> 13.0 dev"}) {
		t.Errorf("core = %s %s %v %v", core.Name, core.Version, core.Toolchain, depLines(core))
	}
	if web := ms["gems/web/web.gemspec"]; web.Toolchain[0] != (Toolchain{"ruby", "3.3.6"}) {
		t.Errorf("web's Ruby, from .ruby-version = %v", web.Toolchain)
	}
	if d := cmp.Diff([]string{" -> gems/web build web", "gems/web -> gems/core build shop_core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "gems/core"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("core problems = %v", got)
	}
	if got := problemsOf(mods, ""); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("the Gemfile's problems = %v", got)
	}
}

func TestComposer(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"composer.json": `{"name": "acme/shop", "require": {"php": "^8.3", "ext-json": "*", "acme/billing": "@dev", "symfony/console": "^7.2"},
			"require-dev": {"phpunit/phpunit": "^11.5"}, "repositories": [{"type": "path", "url": "packages/*"}, {"type": "vcs", "url": "https://example.com/x"}]}`,
		"packages/billing/composer.json": `{"name": "acme/billing", "type": "library", "require": {"php": ">=8.2", "brick/money": "^0.10"}}`,
		"packages/tax/composer.json":     `{"name": "acme/tax", "require": {"acme/billing": "*"}}`,
	})
	shop := ms["composer.json"]
	if shop.Toolchain[0] != (Toolchain{"php", "^8.3"}) || !slices.Equal(depLines(shop),
		[]string{"acme/billing @dev runtime", "symfony/console ^7.2 runtime", "phpunit/phpunit ^11.5 dev"}) {
		t.Errorf("shop = %v %v", shop.Toolchain, depLines(shop))
	}
	if d := cmp.Diff([]node{{"", "module", "", "", []string{"packages/billing", "packages/tax"}}, {"packages/billing", "module", "", "", nil},
		{"packages/tax", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{" -> packages/billing build acme/billing", "packages/tax -> packages/billing build acme/billing"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}

// TestDart: a pub workspace and a melos workspace each list their members; a Flutter app is one module with Dart, Gradle,
// CocoaPods and Xcode.
func TestDart(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"pubspec.yaml": "name: _\nenvironment:\n  sdk: ^3.6.0\nworkspace:\n  - packages/core\n  - app\ndev_dependencies:\n  lints: ^5.0.0\n",
		"packages/core/pubspec.yaml": "name: core\nversion: 1.1.0\nresolution: workspace\nenvironment:\n  sdk: ^3.6.0\n" +
			"dependencies:\n  http: ^1.2.2\n  collection:\n    version: ^1.19.0\n",
		"app/pubspec.yaml": "name: app\npublish_to: none\nresolution: workspace\nenvironment:\n  sdk: ^3.6.0\n  flutter: \">=3.27.0\"\n" +
			"dependencies:\n  flutter:\n    sdk: flutter\n  core:\n    path: ../packages/core\n  provider: ^6.1.2\n",
		"app/ios/Podfile":                          "platform :ios, '13.0'\n",
		"app/ios/Runner.xcodeproj/project.pbxproj": pbxproj(""),
		"app/android/settings.gradle.kts":          "include(\":app\")\n",
		"app/android/app/build.gradle.kts":         "plugins {\n    id(\"com.android.application\")\n    id(\"kotlin-android\")\n}\n",
		"dev/melos.yaml":                           "name: dev\npackages:\n  - 'cli/**'\n",
		"dev/cli/gen/pubspec.yaml":                 "name: gen\ndependencies:\n  args: ^2.6.0\n",
	})
	if core := ms["packages/core/pubspec.yaml"]; core.Version != "1.1.0" || core.Toolchain[0] != (Toolchain{"dart", "^3.6.0"}) ||
		!slices.Equal(depLines(core), []string{"collection ^1.19.0 runtime", "http ^1.2.2 runtime"}) {
		t.Errorf("core = %s %v %v", core.Version, core.Toolchain, depLines(core))
	}
	if d := cmp.Diff([]node{{"packages/core", "module", "", "", nil}, {"app", "module", "", "", nil},
		{"dev", "aggregator", "", "", []string{"dev/cli/gen"}}, {"dev/cli/gen", "module", "", "dev", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if n, _ := mods.Node("app"); !slices.Equal(n.Ecosystems, []string{"pub", "gradle", "cocoapods", "xcode"}) || n.BuildTool != "Flutter" {
		t.Errorf("the Flutter app = %v %s", n.Ecosystems, n.BuildTool)
	}
	if d := cmp.Diff([]string{"app -> app/android bridge Flutter", "app -> app/ios bridge Flutter", "app -> packages/core build core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}

// TestElixirUmbrella: an umbrella's apps are its members; in_umbrella and path dependencies are links.
func TestElixirUmbrella(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"mix.exs": `defmodule Shop.Umbrella.MixProject do
  use Mix.Project
  def project do
    [apps_path: "apps", version: "0.1.0", start_permanent: Mix.env() == :prod, deps: deps()]
  end
  defp deps do
    [{:credo, "~> 1.7", only: [:dev, :test], runtime: false}]
  end
end
`,
		"apps/core/mix.exs": `defmodule Core.MixProject do
  use Mix.Project
  def project do
    [app: :core, version: "0.3.0", elixir: "~> 1.18", deps: deps()]
  end
  defp deps do
    [
      {:ecto_sql, "~> 3.12"},
      {:jason, github: "michalmuskala/jason"},
      {:ex_machina, "~> 2.8", only: :test},
      {:local_lib, path: "../../vendored/local_lib"},
      {:weird, some_function()}
    ]
  end
end
`,
		"apps/web/mix.exs": "defmodule Web.MixProject do\n  def project do\n    [app: :web, deps: deps()]\n  end\n  defp deps do\n    [{:core, in_umbrella: true}, {:phoenix, \"~> 1.7.18\"}]\n  end\nend\n",
	})
	if d := cmp.Diff([]node{{"apps/core", "module", "", "", nil}, {"apps/web", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	core := ms["apps/core/mix.exs"]
	if core.Name != "core" || core.Version != "0.3.0" || core.Toolchain[0] != (Toolchain{"elixir", "~> 1.18"}) ||
		!slices.Equal(depLines(core), []string{"ecto_sql ~> 3.12 runtime", "jason runtime", "ex_machina ~> 2.8 test"}) {
		t.Errorf("core = %s %s %v %v", core.Name, core.Version, core.Toolchain, depLines(core))
	}
	if d := cmp.Diff([]string{"apps/web -> apps/core build core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "apps/core"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("core problems = %v", got)
	}
}

func TestDeno(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"deno.json": `{"workspace": ["./packages/fmt", "./packages/cli"]}`,
		"packages/fmt/deno.jsonc": `{
  // the formatter
  "name": "@acme/fmt",
  "version": "0.2.0",
  "imports": {"@std/assert": "jsr:@std/assert@^1.0.10", "chalk": "npm:chalk@5.4.1", "./local/": "./src/"},
}`,
		"packages/cli/deno.json": `{"name": "@acme/cli", "imports": {"@acme/fmt": "jsr:@acme/fmt@^0.2.0", "@std/cli": "jsr:@std/cli@^1.0.9"}}`,
	})
	if fmt := ms["packages/fmt/deno.jsonc"]; fmt.Name != "@acme/fmt" || fmt.Version != "0.2.0" ||
		!slices.Equal(depLines(fmt), []string{"@std/assert ^1.0.10 runtime", "npm:chalk 5.4.1 runtime"}) {
		t.Errorf("fmt = %s %s %v %v", fmt.Name, fmt.Version, depLines(fmt), fmt.Problems)
	}
	if d := cmp.Diff([]node{{"packages/fmt", "module", "", "", nil}, {"packages/cli", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"packages/cli -> packages/fmt build @acme/fmt"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}
