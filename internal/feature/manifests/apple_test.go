package manifests

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// pbxproj is an Xcode project with Swift sources, its build settings and the package references given.
func pbxproj(refs string) string {
	return `// !$*UTF8*$!
{
	archiveVersion = 1;
	objects = {
		A1000000000000000000000A /* App.swift */ = {isa = PBXFileReference; lastKnownFileType = sourcecode.swift; path = App.swift; sourceTree = "<group>"; };
		B1000000000000000000000B /* Release */ = {
			isa = XCBuildConfiguration;
			buildSettings = {
				MACOSX_DEPLOYMENT_TARGET = 14.0;
				MARKETING_VERSION = 2.3.1;
				SWIFT_VERSION = 6.0;
			};
			name = Release;
		};
` + refs + `
	};
	rootObject = C1000000000000000000000C;
}
`
}

const remoteRef = `		D1000000000000000000000D /* XCRemoteSwiftPackageReference "swift-log" */ = {
			isa = XCRemoteSwiftPackageReference;
			repositoryURL = "https://github.com/apple/swift-log.git";
			requirement = {
				kind = upToNextMajorVersion;
				minimumVersion = 1.6.2;
			};
		};
`

func TestSwiftPackage(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"Package.swift": `// swift-tools-version: 6.0
import PackageDescription

let base = "https://github.com/example"
let package = Package(
    name: "Kit",
    dependencies: [
        .package(url: "https://github.com/apple/swift-argument-parser.git", from: "1.5.0"),
        .package(url: "https://github.com/apple/swift-nio", exact: "2.79.0"),
        .package(url: "git@github.com:pointfreeco/swift-snapshot-testing.git", "1.17.0"..<"2.0.0"),
        .package(url: "https://github.com/example/edge", branch: "main"),
        .package(path: "Packages/Core"),
        .package(url: base + "/hidden", from: "1.0.0"), // not read: the url is not a literal
    ],
    targets: [.executableTarget(name: "kit")]
)
`,
		"Packages/Core/Package.swift": "// swift-tools-version:5.10\nlet package = Package(name: \"Core\")\n",
	})
	kit := ms["Package.swift"]
	if kit.Name != "Kit" || kit.Language != "Swift" || kit.BuildTool != "SwiftPM" || kit.Toolchain[0] != (Toolchain{"swift", "6.0"}) {
		t.Errorf("kit = %+v", kit)
	}
	if d := cmp.Diff([]string{"github.com/apple/swift-argument-parser 1.5.0 runtime", "github.com/apple/swift-nio =2.79.0 runtime",
		"github.com/example/edge main runtime", "github.com/pointfreeco/swift-snapshot-testing 1.17.0..<2.0.0 runtime"}, depLines(kit)); d != "" {
		t.Errorf("kit dependencies (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{" -> Packages/Core build Core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, ""); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("problems = %v", got)
	}
}

// TestXcodeBesideCargo: dedupd's and frinkel's shape, a Cargo workspace beside an Xcode app, read whole: the app is a module with
// the language Swift in the directory that holds the .xcodeproj; a workspace lists it; the workspace inside the project is not one.
func TestXcodeBesideCargo(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"Cargo.toml":                 "[workspace]\nmembers = [\"crates/*\"]\n",
		"crates/core/Cargo.toml":     "[package]\nname = \"dedupd-core\"\n",
		"crates/client/Cargo.toml":   "[package]\nname = \"dedupd-client\"\n[lib]\ncrate-type = [\"staticlib\"]\n[dependencies]\nuniffi = \"0.29\"\n",
		"Packages/Kit/Package.swift": "let package = Package(name: \"Kit\")\n",
		"macos-app/Dedupd.xcodeproj/project.pbxproj": pbxproj(remoteRef + `		E1000000000000000000000E /* XCLocalSwiftPackageReference "Kit" */ = {
			isa = XCLocalSwiftPackageReference;
			relativePath = ../Packages/Kit;
		};
`),
		"macos-app/Dedupd.xcodeproj/project.xcworkspace/contents.xcworkspacedata": `<?xml version="1.0" encoding="UTF-8"?><Workspace version="1.0"><FileRef location="self:"></FileRef></Workspace>`,
		"macos-app/DedupdClient/Generated/dedupd_client.swift":                    "",
		"Dedupd.xcworkspace/contents.xcworkspacedata": `<?xml version="1.0" encoding="UTF-8"?>
<Workspace version="1.0"><FileRef location="group:macos-app/Dedupd.xcodeproj"></FileRef><FileRef location="group:Cargo.toml"></FileRef></Workspace>`,
	})
	app := ms["macos-app/Dedupd.xcodeproj/project.pbxproj"]
	if app.Name != "Dedupd" || app.Version != "2.3.1" || app.Language != "Swift" ||
		!slices.Equal(depLines(app), []string{"github.com/apple/swift-log ^1.6.2 runtime"}) {
		t.Errorf("app = %s %s %s %v", app.Name, app.Version, app.Language, depLines(app))
	}
	if d := cmp.Diff([]Toolchain{{"macos", "14.0"}, {"swift", "6.0"}}, app.Toolchain); d != "" {
		t.Errorf("app toolchains (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]node{{"crates/client", "module", "", "", nil}, {"crates/core", "module", "", "", nil},
		{"macos-app", "module", "", "", nil}, {"Packages/Kit", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if n, _ := mods.Node("macos-app"); n.Language != "Swift" || n.BuildTool != "Xcode" || !slices.Equal(n.Ecosystems, []string{"xcode"}) {
		t.Errorf("the app = %+v", n)
	}
	if d := cmp.Diff([]string{"macos-app -> Packages/Kit build Kit", "macos-app -> crates/client bridge UniFFI"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}

func TestCocoaPods(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"ios/Shop.xcodeproj/project.pbxproj": pbxproj(""),
		"ios/Podfile": `platform :ios, '16.0'
use_frameworks!

target 'Shop' do
  pod 'Alamofire', '~> 5.9'
  pod 'Firebase/Analytics' # the version the lock file holds
  pod 'LocalKit', :path => '../LocalKit'
  pod name_from_somewhere
end
`,
		"ios/Podfile.lock": "PODS:\n  - Alamofire (5.10.2)\n  - Firebase/Analytics (11.6.0):\n    - Firebase/Core\n  - LocalKit (0.1.0)\nCOCOAPODS: 1.16.2\n",
		"LocalKit/LocalKit.podspec": `Pod::Spec.new do |s|
  s.name         = 'LocalKit'
  s.version      = '0.1.0'
  s.swift_version = '5.9'
  s.ios.deployment_target = '15.0'
  s.dependency 'SwiftyJSON', '~> 5.0'
end
`,
	})
	pods := ms["ios/Podfile"]
	if d := cmp.Diff([]string{"Alamofire ~> 5.9 runtime", "Firebase/Analytics 11.6.0 runtime"}, depLines(pods)); d != "" {
		t.Errorf("Podfile (-want +got):\n%s", d)
	}
	if pods.Toolchain[0] != (Toolchain{"ios", "16.0"}) {
		t.Errorf("Podfile platform = %v", pods.Toolchain)
	}
	kit := ms["LocalKit/LocalKit.podspec"]
	if kit.Name != "LocalKit" || kit.Version != "0.1.0" || kit.Language != "Swift" || !slices.Equal(depLines(kit), []string{"SwiftyJSON ~> 5.0 runtime"}) ||
		!slices.Contains(kit.Toolchain, Toolchain{"ios", "15.0"}) {
		t.Errorf("podspec = %+v", kit)
	}
	if n, _ := mods.Node("ios"); !slices.Equal(n.Ecosystems, []string{"cocoapods", "xcode"}) || n.Language != "Swift" {
		t.Errorf("the app = %+v", n)
	}
	if d := cmp.Diff([]string{"ios -> LocalKit build LocalKit"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "ios"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("problems = %v", got)
	}
}

// TestMobilePairs: a React Native app is one module with npm, Gradle, CocoaPods and Xcode; so is a Capacitor app below the root.
func TestMobilePairs(t *testing.T) {
	_, mods := read(t, map[string]string{
		"package.json":                                 `{"name": "shop", "dependencies": {"react-native": "0.76.5", "react": "18.3.1"}}`,
		"ios/Podfile":                                  "platform :ios, '15.1'\ntarget 'Shop' do\nend\n",
		"ios/Shop.xcodeproj/project.pbxproj":           pbxproj(""),
		"android/settings.gradle":                      "rootProject.name = 'Shop'\ninclude ':app'\n",
		"android/build.gradle":                         "buildscript { dependencies { classpath('com.android.tools.build:gradle') } }\n",
		"android/app/build.gradle":                     "apply plugin: 'com.android.application'\ndependencies {\n  implementation 'androidx.core:core-ktx:1.15.0'\n}\n",
		"mobile/package.json":                          `{"name": "field", "dependencies": {"@capacitor/core": "7.0.0"}}`,
		"mobile/ios/App/Podfile":                       "platform :ios, '14.0'\n",
		"mobile/ios/App/App.xcodeproj/project.pbxproj": pbxproj(""),
		"mobile/android/app/build.gradle":              "apply plugin: 'com.android.application'\n",
	})
	if d := cmp.Diff([]node{{"", "module", "", "", nil}, {"mobile", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if n, _ := mods.Node(""); !slices.Equal(n.Ecosystems, []string{"npm", "gradle", "cocoapods", "xcode"}) {
		t.Errorf("the React Native app's ecosystems = %v", n.Ecosystems)
	}
	if n, _ := mods.Node("mobile"); !slices.Equal(n.Ecosystems, []string{"npm", "gradle", "cocoapods", "xcode"}) {
		t.Errorf("the Capacitor app's ecosystems = %v", n.Ecosystems)
	}
	if d := cmp.Diff([]string{" -> android bridge React Native", " -> ios bridge React Native",
		"mobile -> mobile/android/app bridge Capacitor", "mobile -> mobile/ios/App bridge Capacitor"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}
