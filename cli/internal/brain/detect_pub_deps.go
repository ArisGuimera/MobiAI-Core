package brain

import (
	"path"
	"strings"
)

// pubMatchers maps pub.dev packages to a label and a bucket on Scan. They
// match whole package names declared in a pubspec.yaml, not substrings like
// techMatchers: names such as `get` or `http` would hit almost any file.
var pubMatchers = []struct {
	Label    string
	Bucket   string
	Packages []string
}{
	// UI
	{"go_router", "ui", []string{"go_router"}},
	{"auto_route", "ui", []string{"auto_route"}},

	// State management
	{"riverpod", "state_management", []string{"riverpod", "flutter_riverpod", "hooks_riverpod"}},
	{"bloc", "state_management", []string{"bloc", "flutter_bloc"}},
	{"provider", "state_management", []string{"provider"}},
	{"getx", "state_management", []string{"get"}},
	{"mobx", "state_management", []string{"mobx", "flutter_mobx"}},

	// DI
	{"get_it", "di", []string{"get_it"}},
	{"injectable", "di", []string{"injectable"}},

	// Network
	{"dio", "network", []string{"dio"}},
	{"http", "network", []string{"http"}},
	{"retrofit", "network", []string{"retrofit"}},
	{"chopper", "network", []string{"chopper"}},

	// Persistence
	{"drift", "persistence", []string{"drift"}},
	{"sqflite", "persistence", []string{"sqflite"}},
	{"hive", "persistence", []string{"hive", "hive_flutter", "hive_ce", "hive_ce_flutter"}},
	{"isar", "persistence", []string{"isar", "isar_community"}},
	{"objectbox", "persistence", []string{"objectbox"}},
	{"shared_preferences", "persistence", []string{"shared_preferences"}},

	// Serialization
	{"freezed", "serialization", []string{"freezed", "freezed_annotation"}},
	{"json_serializable", "serialization", []string{"json_serializable", "json_annotation"}},

	// Testing
	{"flutter_test", "testing", []string{"flutter_test"}},
	{"integration_test", "testing", []string{"integration_test"}},
	{"mocktail", "testing", []string{"mocktail"}},
	{"mockito", "testing", []string{"mockito"}},
	{"bloc_test", "testing", []string{"bloc_test"}},
	{"patrol", "testing", []string{"patrol"}},

	// Integrations
	{"firebase", "integrations", []string{"firebase_core"}},
	{"sentry", "integrations", []string{"sentry", "sentry_flutter"}},
	{"supabase", "integrations", []string{"supabase", "supabase_flutter"}},
}

// detectPubDeps bucketizes the packages declared in every pubspec.yaml of
// the tree. pubspec.lock is left out on purpose: it also lists transitive
// packages the project never chose.
func detectPubDeps(idx *scanIndex, s *Scan) {
	declared := map[string]struct{}{}
	for p, content := range idx.files {
		if path.Base(p) == "pubspec.yaml" {
			addDeclaredPubPackages(content, declared)
		}
	}
	for _, m := range pubMatchers {
		for _, pkg := range m.Packages {
			if _, ok := declared[pkg]; ok {
				appendBucket(s, m.Bucket, m.Label)
				break
			}
		}
	}
}

// addDeclaredPubPackages adds to into the package names under
// `dependencies:` and `dev_dependencies:`. A plain line reader: only keys at
// the section's first indentation level are packages, deeper ones are their
// options (sdk:, git:, path:).
func addDeclaredPubPackages(content []byte, into map[string]struct{}) {
	inDeps := false
	indent := 0
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, _, isKey := strings.Cut(trimmed, ":")
		lineIndent := len(line) - len(strings.TrimLeft(line, " "))
		if lineIndent == 0 {
			inDeps = isKey && (key == "dependencies" || key == "dev_dependencies")
			indent = 0
			continue
		}
		if !inDeps || !isKey {
			continue
		}
		if indent == 0 {
			indent = lineIndent
		}
		if lineIndent == indent {
			into[key] = struct{}{}
		}
	}
}
