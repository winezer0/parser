package basetypes

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	MetaSystemVersion        = "system_version"
	MetaSystemPlatform       = "system_platform"
	MetaCallableAvailability = "callable_availability"
	MetaCallableSignatures   = "callable_signatures"
)

// SystemEnvironment records explicit target evidence, never the indexing host's OS.
type SystemEnvironment struct {
	Version  string `json:"version,omitempty" yaml:"version,omitempty"`
	Platform string `json:"platform,omitempty" yaml:"platform,omitempty"`
}

// CallableAvailability bounds a declaration by language/runtime version and target OS.
// Since is inclusive and Before is exclusive; an absent required fact stays unknown.
type CallableAvailability struct {
	Since     string   `json:"since,omitempty" yaml:"since,omitempty"`
	Before    string   `json:"before,omitempty" yaml:"before,omitempty"`
	Platforms []string `json:"platforms,omitempty" yaml:"platforms,omitempty"`
}

// Validate rejects ambiguous version expressions and noncanonical platform identifiers.
func (environment SystemEnvironment) Validate() error {
	if environment.Version != "" && !validSystemVersion(environment.Version) {
		return fmt.Errorf("invalid system version %q: require a numeric dotted version", environment.Version)
	}
	if !validSystemPlatform(environment.Platform) {
		return fmt.Errorf("invalid system platform %q", environment.Platform)
	}
	return nil
}

// Validate checks version ordering and duplicate platform constraints.
func (availability CallableAvailability) Validate() error {
	for _, version := range []string{availability.Since, availability.Before} {
		if version != "" && !validSystemVersion(version) {
			return fmt.Errorf("invalid availability version %q", version)
		}
	}
	if availability.Since != "" && availability.Before != "" && compareSystemVersions(availability.Since, availability.Before) >= 0 {
		return fmt.Errorf("availability since must precede before")
	}
	seen := map[string]bool{}
	for _, platform := range availability.Platforms {
		if platform == "" || !validSystemPlatform(platform) || seen[platform] {
			return fmt.Errorf("invalid or duplicate availability platform %q", platform)
		}
		seen[platform] = true
	}
	return nil
}

// Allows reports a strict deployment match; false includes missing evidence.
// This informational check must not gate audit identities, flows or vulnerability candidates.
func (availability CallableAvailability) Allows(environment SystemEnvironment) bool {
	if availability.Validate() != nil || environment.Validate() != nil {
		return false
	}
	if availability.Since != "" || availability.Before != "" {
		if environment.Version == "" {
			return false
		}
		if availability.Since != "" && compareSystemVersions(environment.Version, availability.Since) < 0 {
			return false
		}
		if availability.Before != "" && compareSystemVersions(environment.Version, availability.Before) >= 0 {
			return false
		}
	}
	if len(availability.Platforms) == 0 {
		return true
	}
	for _, platform := range availability.Platforms {
		if environment.Platform == platform {
			return true
		}
	}
	return false
}

// SystemEnvironmentFromMeta reads stable string facts equally before and after persistence.
func SystemEnvironmentFromMeta(meta map[string]any) SystemEnvironment {
	version, _ := meta[MetaSystemVersion].(string)
	platform, _ := meta[MetaSystemPlatform].(string)
	return SystemEnvironment{Version: version, Platform: platform}
}

// validSystemVersion accepts only bounded numeric components, without ranges or prereleases.
func validSystemVersion(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || strings.Trim(part, "0123456789") != "" {
			return false
		}
		if _, err := strconv.ParseUint(part, 10, 32); err != nil {
			return false
		}
	}
	return true
}

// compareSystemVersions compares validated versions numerically with zero-filled trailing components.
func compareSystemVersions(left, right string) int {
	lhs, rhs := strings.Split(left, "."), strings.Split(right, ".")
	for i := 0; i < len(lhs) || i < len(rhs); i++ {
		var a, b uint64
		if i < len(lhs) {
			a, _ = strconv.ParseUint(lhs[i], 10, 32)
		}
		if i < len(rhs) {
			b, _ = strconv.ParseUint(rhs[i], 10, 32)
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	return 0
}

// validSystemPlatform recognizes target OS identifiers shared by catalog consumers.
func validSystemPlatform(platform string) bool {
	switch platform {
	case "", "windows", "linux", "darwin", "freebsd", "openbsd", "netbsd", "dragonfly", "android", "ios", "solaris", "illumos", "aix", "plan9", "js", "wasip1":
		return true
	default:
		return false
	}
}
