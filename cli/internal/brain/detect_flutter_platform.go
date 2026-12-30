package brain

import (
	"path"
	"strings"
)

// detectFlutter registers Flutter signals. Triggered by a pubspec.yaml
// containing a `flutter:` key (Dart packages without Flutter use the same
// file but lack that section), at the root or, in a monorepo, in a nested
// app.
func detectFlutter(idx *scanIndex, s *Scan, types, platforms map[string]struct{}) {
	pubspecs := flutterPubspecs(idx)
	if len(pubspecs) == 0 {
		return
	}
	types[ProjectTypeFlutter] = struct{}{}
	// On equal depth prefer a runnable app over plugins and packages.
	s.DetectedFiles["pubspec_yaml"] = shallowest(pubspecs, func(p string) bool {
		return idx.hasFile(path.Join(path.Dir(p), "lib/main.dart"))
	})

	for _, p := range pubspecs {
		if idx.hasDir(path.Join(path.Dir(p), "android")) {
			platforms[PlatformAndroid] = struct{}{}
		}
		if idx.hasDir(path.Join(path.Dir(p), "ios")) {
			platforms[PlatformIOS] = struct{}{}
		}
	}
	platforms[PlatformShared] = struct{}{}
}

// flutterPubspecs returns the pubspecs that make this a Flutter project:
// the root one if it is Flutter, otherwise the nested ones sitting next to
// an android/ or ios/ directory. That leaves out add-to-app modules, whose
// platform directories are hidden (.android/, .ios/). Nested pubspecs don't
// count when the root is itself a native or React Native project: there
// Flutter is a sample or an embedded module.
func flutterPubspecs(idx *scanIndex) []string {
	if isFlutterPubspec(idx.content("pubspec.yaml")) {
		return []string{"pubspec.yaml"}
	}
	if hasRootHostProject(idx) {
		return nil
	}
	var nested []string
	for p, content := range idx.files {
		if path.Base(p) != "pubspec.yaml" || !isFlutterPubspec(content) {
			continue
		}
		dir := path.Dir(p)
		if idx.hasDir(path.Join(dir, "android")) || idx.hasDir(path.Join(dir, "ios")) {
			nested = append(nested, p)
		}
	}
	return nested
}

func isFlutterPubspec(content []byte) bool {
	text := string(content)
	return strings.Contains(text, "\nflutter:") || strings.HasPrefix(text, "flutter:")
}

// hasRootHostProject reports whether the repo root holds a Gradle, iOS or
// React Native project.
func hasRootHostProject(idx *scanIndex) bool {
	for _, name := range []string{
		"settings.gradle.kts", "settings.gradle",
		"build.gradle.kts", "build.gradle",
		"Package.swift", "Podfile",
	} {
		if idx.hasFile(name) {
			return true
		}
	}
	for p, isDir := range idx.allPaths {
		if isDir && !strings.Contains(p, "/") &&
			(strings.HasSuffix(p, ".xcodeproj") || strings.HasSuffix(p, ".xcworkspace")) {
			return true
		}
	}
	return strings.Contains(string(idx.content("package.json")), "\"react-native\"")
}
