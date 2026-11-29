// Package config reads splice's user-facing settings from
// $HOME/.splice/config.json (global), then overlays
// <cwd>/.splice/config.json (project-local) when cwd is known. Defaults apply
// when both are absent.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config is the structured form of the JSON file. Always treat zero values
// as "not configured" and fall back to defaults via Resolved().
type Config struct {
	// AskOnIntercept controls whether intercepts surface as a Claude Code
	// permission prompt (true) or a hard deny with cached injection (false).
	// Pointer so we can distinguish "absent" from "explicitly false".
	AskOnIntercept *bool `json:"ask_on_intercept,omitempty"`

	// Language sets the prompt language for runtime messages ("en" or "zh").
	// Defaults to "en".
	Language *string `json:"language,omitempty"`

	// SnapshotEvictionAfter is the number of consecutive PreToolUse events
	// after a compaction that may pass without producing a cache hit before
	// splice drops the snapshot entirely. A cache hit resets the counter.
	// Set to 0 to disable eviction (snapshot survives until the next freeze
	// or session deletion). Pointer to distinguish absent-from-explicit-zero.
	SnapshotEvictionAfter *int `json:"snapshot_eviction_after,omitempty"`

	// NeverCacheBashPatterns are user-provided Bash command patterns whose
	// results should always be re-queried after compaction. This is for live
	// status checks such as simulator logs, queues, and process probes.
	NeverCacheBashPatterns *[]string `json:"never_cache_bash_patterns,omitempty"`

	// ForceCacheBashPatterns are project-specific Bash commands whose
	// successful terminal results are stable enough to restore after
	// compaction, even if splice's built-in classifier does not know them.
	// Known dangerous shell syntax and mutating prefixes still win.
	ForceCacheBashPatterns *[]string `json:"force_cache_bash_patterns,omitempty"`

	// ForceFenceBashPatterns are project-specific Bash commands that should
	// always invalidate earlier cached facts and should never be restored as
	// cached results, even if they look read-only to the built-in classifier.
	ForceFenceBashPatterns *[]string `json:"force_fence_bash_patterns,omitempty"`
}

// Resolved holds the post-default decision values.
type Resolved struct {
	AskOnIntercept         bool
	Language               string
	SnapshotEvictionAfter  int
	NeverCacheBashPatterns []string
	ForceCacheBashPatterns []string
	ForceFenceBashPatterns []string
}

// Load reads user-global config first, overlays project-local config when cwd is
// known, then applies defaults.
// Errors only on malformed JSON — missing files are silently treated as empty.
func Load(cwd string) (Resolved, error) {
	merged := Config{}

	if home, err := os.UserHomeDir(); err == nil {
		if c, err := readIfExists(filepath.Join(home, ".splice", "config.json")); err != nil {
			return Resolved{}, err
		} else if c != nil {
			merged = mergeOver(merged, *c)
		}
	}

	if cwd != "" {
		if c, err := readIfExists(filepath.Join(cwd, ".splice", "config.json")); err != nil {
			return Resolved{}, err
		} else if c != nil {
			merged = mergeOver(merged, *c)
		}
	}

	return resolved(merged), nil
}

func readIfExists(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	if len(raw) == 0 {
		return &Config{}, nil
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return &c, nil
}

func mergeOver(base, top Config) Config {
	if top.AskOnIntercept != nil {
		base.AskOnIntercept = top.AskOnIntercept
	}
	if top.Language != nil {
		base.Language = top.Language
	}
	if top.SnapshotEvictionAfter != nil {
		base.SnapshotEvictionAfter = top.SnapshotEvictionAfter
	}
	if top.NeverCacheBashPatterns != nil {
		base.NeverCacheBashPatterns = top.NeverCacheBashPatterns
	}
	if top.ForceCacheBashPatterns != nil {
		base.ForceCacheBashPatterns = top.ForceCacheBashPatterns
	}
	if top.ForceFenceBashPatterns != nil {
		base.ForceFenceBashPatterns = top.ForceFenceBashPatterns
	}
	return base
}

// DefaultLanguage is the default language for runtime hook messages.
const DefaultLanguage = "en"

// DefaultSnapshotEvictionAfter is the threshold splice uses when the
// user hasn't configured one. Tuned roughly to "a normal user takes
// 20-ish tool calls to wander away from a topic" — small enough to
// drop stale snapshots quickly, large enough that legitimate post-
// compact re-runs (which usually happen within the first few tool
// calls) still get the cache benefit.
const DefaultSnapshotEvictionAfter = 20

func normalizeLanguage(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "zh" || s == "chinese" || strings.HasPrefix(s, "zh-") || strings.HasPrefix(s, "zh_") {
		return "zh"
	}
	return DefaultLanguage
}

func resolved(c Config) Resolved {
	r := Resolved{
		AskOnIntercept:        true, // default
		Language:              DefaultLanguage,
		SnapshotEvictionAfter: DefaultSnapshotEvictionAfter,
	}
	if c.AskOnIntercept != nil {
		r.AskOnIntercept = *c.AskOnIntercept
	}
	if c.Language != nil && strings.TrimSpace(*c.Language) != "" {
		r.Language = normalizeLanguage(*c.Language)
	}
	if c.SnapshotEvictionAfter != nil {
		r.SnapshotEvictionAfter = *c.SnapshotEvictionAfter
	}
	if c.NeverCacheBashPatterns != nil {
		r.NeverCacheBashPatterns = append([]string(nil), (*c.NeverCacheBashPatterns)...)
	}
	if c.ForceCacheBashPatterns != nil {
		r.ForceCacheBashPatterns = append([]string(nil), (*c.ForceCacheBashPatterns)...)
	}
	if c.ForceFenceBashPatterns != nil {
		r.ForceFenceBashPatterns = append([]string(nil), (*c.ForceFenceBashPatterns)...)
	}
	return r
}
