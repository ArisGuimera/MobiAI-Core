package brain

import (
	"path/filepath"
	"reflect"
	"testing"
)

const flutterAppPubspec = "name: app\ndependencies:\n  flutter:\n    sdk: flutter\nflutter:\n  uses-material-design: true\n"

func scanTree(t *testing.T, files map[string]string, dirs ...string) *Scan {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, files)
	for _, dir := range dirs {
		mustMkdir(t, filepath.Join(root, filepath.FromSlash(dir)))
	}
	s, err := ScanProject(root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScan_FlutterLibraries(t *testing.T) {
	s := scanTree(t, map[string]string{"pubspec.yaml": `name: app
dependencies:
  flutter:
    sdk: flutter
  # state
  flutter_riverpod: ^2.6.1
  flutter_bloc: ^9.0.0
  go_router: ^15.0.0
  get_it: ^8.0.0
  dio: ^5.8.0
  drift:
    git:
      url: https://example.com/drift.git
  freezed_annotation: ^3.0.0
  firebase_core: ^3.13.0
  sentry_flutter: ^8.14.0

dev_dependencies:
  flutter_test:
    sdk: flutter
  mocktail: ^1.0.4
  json_serializable: ^6.9.0

flutter:
  uses-material-design: true
`})
	for _, tc := range []struct {
		bucket    string
		got, want []string
	}{
		{"UI", s.UI, []string{"go_router"}},
		{"State", s.State, []string{"bloc", "riverpod"}},
		{"DI", s.DI, []string{"get_it"}},
		{"Network", s.Network, []string{"dio"}},
		{"Persistence", s.Persistence, []string{"drift"}},
		{"Serialization", s.Serialization, []string{"freezed", "json_serializable"}},
		{"Testing", s.Testing, []string{"flutter_test", "mocktail"}},
		{"Integrations", s.Integrations, []string{"firebase", "sentry"}},
	} {
		if !reflect.DeepEqual(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", tc.bucket, tc.got, tc.want)
		}
	}
}

// Only what the project declares counts: not transitive packages in the
// lock, comments, overrides, options nested under a package, or names that
// merely contain a known one.
func TestScan_FlutterIgnoresUndeclaredLibraries(t *testing.T) {
	s := scanTree(t, map[string]string{
		"pubspec.yaml": `name: provider
description: "dio: and http: in prose"
dependencies:
  my_dio: ^1.0.0
  # dio: ^5.8.0
  local_pkg:
    path: ../http
    get: nested
dependency_overrides:
  http: ^1.2.0
flutter:
  assets:
    - assets/hive
`,
		"pubspec.lock": "packages:\n  provider:\n    dependency: transitive\n    version: \"6.1.0\"\n  http:\n    dependency: transitive\n    version: \"1.2.2\"\n",
	})
	for bucket, got := range map[string][]string{
		"State":       s.State,
		"Network":     s.Network,
		"Persistence": s.Persistence,
	} {
		if len(got) != 0 {
			t.Errorf("%s = %v, want empty", bucket, got)
		}
	}
}

func TestDeclaredPubPackages_Formats(t *testing.T) {
	for name, content := range map[string]string{
		"crlf":           "dependencies:\r\n  dio: ^5.8.0\r\n  http: any\r\n",
		"wide indent":    "dependencies:\n    dio:\n        git: x\n    http: any\n",
		"header comment": "dependencies: # runtime\n\n  dio: ^5.8.0\n# loose comment\n  http: any\n",
		"both sections":  "dependencies:\n  dio: ^5.8.0\ndev_dependencies:\n  http: any\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := map[string]struct{}{}
			addDeclaredPubPackages([]byte(content), got)
			want := map[string]struct{}{"dio": {}, "http": {}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestScan_FlutterMonorepo(t *testing.T) {
	files := map[string]string{
		"pubspec.yaml":                             "name: workspace\nworkspace:\n  - apps/mobile\n",
		"apps/mobile/pubspec.yaml":                 flutterAppPubspec,
		"apps/mobile/lib/main.dart":                "void main() {}\n",
		"apps/mobile/android/app/build.gradle.kts": `plugins { id("com.android.application") }`,
		"apps/mobile/ios/Podfile":                  "platform :ios, '13.0'\n",
		// Sorts first at the same depth, but it is a plugin, not the app.
		"apps/camera/pubspec.yaml":         "name: camera\nflutter:\n  plugin:\n    platforms:\n",
		"apps/camera/android/build.gradle": "",
		"packages/data/pubspec.yaml":       "name: data\ndependencies:\n  dio: ^5.8.0\n",
	}
	// Map iteration order is randomized per run; repeat to catch it.
	for i := 0; i < 30; i++ {
		s := scanTree(t, files)
		if s.ProjectType != ProjectTypeFlutter {
			t.Fatalf("run %d: ProjectType = %q, want %q", i, s.ProjectType, ProjectTypeFlutter)
		}
		if got := s.DetectedFiles["pubspec_yaml"]; got != "apps/mobile/pubspec.yaml" {
			t.Fatalf("run %d: pubspec_yaml = %q, want apps/mobile/pubspec.yaml", i, got)
		}
		if want := []string{PlatformAndroid, PlatformIOS, PlatformShared}; !reflect.DeepEqual(s.Platforms, want) {
			t.Fatalf("run %d: Platforms = %v, want %v", i, s.Platforms, want)
		}
		if !contains(s.Network, "dio") {
			t.Fatalf("run %d: Network = %v, want dio from packages/data", i, s.Network)
		}
	}
}

func TestScan_RootFlutterAppWinsOverNested(t *testing.T) {
	s := scanTree(t, map[string]string{
		"pubspec.yaml":             flutterAppPubspec,
		"packages/ui/pubspec.yaml": flutterAppPubspec,
	}, "packages/ui/android")
	if got := s.DetectedFiles["pubspec_yaml"]; got != "pubspec.yaml" {
		t.Errorf("pubspec_yaml = %q, want pubspec.yaml", got)
	}
}

// A native or React Native repo that embeds or ships Flutter code keeps its
// own type.
func TestScan_NestedFlutterDoesNotOverrideHostProject(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		dirs  []string
		want  string
	}{
		{"android", map[string]string{
			"settings.gradle.kts":  "",
			"app/build.gradle.kts": `plugins { id("com.android.application") }`,
		}, nil, ProjectTypeAndroid},
		{"ios podfile", map[string]string{"Podfile": ""}, nil, ProjectTypeIOS},
		{"ios xcodeproj", nil, []string{"App.xcodeproj"}, ProjectTypeIOS},
		{"spm", map[string]string{"Package.swift": ""}, nil, ProjectTypeIOS},
		{"react native", map[string]string{
			"package.json":    `{"dependencies":{"react-native":"0.76.0"}}`,
			"metro.config.js": "",
		}, nil, ProjectTypeReactNative},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"samples/flutter/pubspec.yaml": flutterAppPubspec}
			for k, v := range tc.files {
				files[k] = v
			}
			s := scanTree(t, files, append(tc.dirs, "samples/flutter/android")...)
			if s.ProjectType != tc.want {
				t.Errorf("ProjectType = %q, want %q", s.ProjectType, tc.want)
			}
		})
	}
}

// An add-to-app module has no android/ or ios/ of its own (the tool
// generates hidden .android/ and .ios/), so it isn't an app.
func TestScan_NestedAddToAppModuleIsNotAnApp(t *testing.T) {
	s := scanTree(t, map[string]string{
		"android/app/build.gradle.kts": `plugins { id("com.android.application") }`,
		"flutter_module/pubspec.yaml":  "name: m\nflutter:\n  module:\n    androidX: true\n",
	}, "flutter_module/.android")
	if s.ProjectType != ProjectTypeAndroid {
		t.Errorf("ProjectType = %q, want %q", s.ProjectType, ProjectTypeAndroid)
	}
}
