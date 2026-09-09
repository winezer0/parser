package callable

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// ErrAccessBoundaryInvalid identifies malformed boundary facts or roots.
var ErrAccessBoundaryInvalid = errors.New("invalid access boundary")

// ErrAccessBoundaryStateInvalid identifies a state that is not valid for the current validation stage.
var ErrAccessBoundaryStateInvalid = errors.New("invalid access boundary state")

// ErrAccessBoundaryIdentityIncomplete identifies a persisted boundary lacking required identity facts.
var ErrAccessBoundaryIdentityIncomplete = errors.New("incomplete access boundary identity")

// ErrAccessBoundaryMarker identifies a parser marker that was not materialized before indexing.
var ErrAccessBoundaryMarker = errors.New("unmaterialized access boundary marker")

// AccessBoundaryFingerprint returns a stable digest of normalized state and facts.
func AccessBoundaryFingerprint(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	boundaries := cloneAccessBoundaries(node.AccessBoundaries)
	sort.Slice(boundaries, func(left, right int) bool { return boundaryKey(boundaries[left]) < boundaryKey(boundaries[right]) })
	for index := range boundaries {
		boundaries[index].Grants = normalizeAccessGrants(boundaries[index].Grants)
	}
	payload, _ := json.Marshal(struct {
		State      basetypes.AccessBoundaryState  `json:"state"`
		Boundaries []basetypes.AccessBoundaryFact `json:"boundaries"`
	}{State: node.AccessBoundaryState, Boundaries: boundaries})
	digest := sha256.Sum256(payload)
	return hex.EncodeToString(digest[:])
}

// NormalizeAccessBoundaries trims, deduplicates, and deterministically orders access facts.
func NormalizeAccessBoundaries(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	boundaries := AccessBoundaries(node)
	merged := make(map[string]basetypes.AccessBoundaryFact, len(boundaries))
	for index := range boundaries {
		boundary := &boundaries[index]
		boundary.Root = strings.TrimSpace(strings.ReplaceAll(boundary.Root, "\\", "/"))
		boundary.Identity = strings.TrimSpace(boundary.Identity)
		if err := validateGrantInput(boundary.Grants); err != nil {
			return err
		}
		if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
			root, err := NormalizeAccessBoundaryRoot(boundary.Root)
			if err != nil {
				return err
			}
			boundary.Root = root
		} else if boundary.Root != "" {
			return invalidAccessBoundaryf("access boundary root is only valid for directory subtree scope")
		}
		boundary.Grants = normalizeAccessGrants(boundary.Grants)
		if err := validateBoundaryShape(*boundary); err != nil {
			return err
		}
		key := boundaryKey(*boundary)
		if existing, ok := merged[key]; ok {
			existing.Grants = normalizeAccessGrants(append(existing.Grants, boundary.Grants...))
			merged[key] = existing
			continue
		}
		merged[key] = *boundary
	}
	boundaries = boundaries[:0]
	for _, boundary := range merged {
		boundaries = append(boundaries, boundary)
	}
	sort.Slice(boundaries, func(left, right int) bool {
		return boundaryKey(boundaries[left]) < boundaryKey(boundaries[right])
	})
	SetAccessBoundaries(node, boundaries)
	return nil
}

// ValidateParsedAccessBoundaries validates parser output before index identities are known.
func ValidateParsedAccessBoundaries(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	if node.AccessBoundaryState != basetypes.AccessBoundaryStateParsed && node.AccessBoundaryState != basetypes.AccessBoundaryStateUnknown && node.AccessBoundaryState != "" {
		return fmt.Errorf("%w: parsed state %q", ErrAccessBoundaryStateInvalid, node.AccessBoundaryState)
	}
	return validateBoundaryFacts(node, false)
}

// ValidateIndexedAccessBoundaries validates facts that are eligible for persistence.
func ValidateIndexedAccessBoundaries(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	if node.AccessBoundaryState != basetypes.AccessBoundaryStateComplete && node.AccessBoundaryState != basetypes.AccessBoundaryStateIncomplete {
		return fmt.Errorf("%w: indexed state %q", ErrAccessBoundaryStateInvalid, node.AccessBoundaryState)
	}
	if err := validateBoundaryFacts(node, true); err != nil {
		return err
	}
	if node.AccessBoundaryState == basetypes.AccessBoundaryStateComplete {
		for _, boundary := range AccessBoundaries(node) {
			if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
				return fmt.Errorf("%w: %s", ErrAccessBoundaryIdentityIncomplete, boundaryKey(boundary))
			}
		}
	} else if len(AccessBoundaries(node)) == 0 {
		return fmt.Errorf("%w: no fact", ErrAccessBoundaryIdentityIncomplete)
	} else if !hasIncompleteBoundary(node) {
		return fmt.Errorf("%w: no incomplete fact", ErrAccessBoundaryIdentityIncomplete)
	}
	if node.AccessBoundaryState == basetypes.AccessBoundaryStateIncomplete {
		for _, boundary := range AccessBoundaries(node) {
			if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
				if err := validateIndexedBoundaryRoot(boundary.Root); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateBoundaryFacts(node *basetypes.Node, indexed bool) error {
	boundaries := AccessBoundaries(node)
	seen := make(map[string]struct{}, len(boundaries))
	for _, boundary := range boundaries {
		if err := validateBoundaryShape(boundary); err != nil {
			return err
		}
		key := boundaryKey(boundary)
		if _, exists := seen[key]; exists {
			return invalidAccessBoundaryf("duplicate access boundary %q", key)
		}
		seen[key] = struct{}{}
		if indexed && boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "" {
			return invalidAccessBoundaryf("directory subtree boundary has empty root")
		}
		if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
			if indexed {
				if err := validateIndexedBoundaryRoot(boundary.Root); err != nil {
					return err
				}
			} else if _, err := NormalizeAccessBoundaryRoot(boundary.Root); err != nil {
				return err
			}
		} else if boundary.Root != "" {
			return invalidAccessBoundaryf("access boundary root is only valid for directory subtree scope")
		}
	}
	return nil
}

func validateBoundaryShape(boundary basetypes.AccessBoundaryFact) error {
	switch boundary.Scope {
	case basetypes.AccessScopeUnrestricted, basetypes.AccessScopeFile, basetypes.AccessScopePackage, basetypes.AccessScopeModule, basetypes.AccessScopeProject,
		basetypes.AccessScopeCompilationModule, basetypes.AccessScopeAssembly, basetypes.AccessScopeCrate, basetypes.AccessScopeDirectorySubtree:
	default:
		return invalidAccessBoundaryf("invalid access boundary scope %q", boundary.Scope)
	}
	if boundary.Origin != basetypes.AccessBoundaryOriginDeclaration && boundary.Origin != basetypes.AccessBoundaryOriginContainer {
		return invalidAccessBoundaryf("invalid access boundary origin %q", boundary.Origin)
	}
	if len(boundary.Grants) > 0 && (boundary.Scope == basetypes.AccessScopeFile || boundary.Scope == basetypes.AccessScopeDirectorySubtree) {
		return invalidAccessBoundaryf("grants are not supported for %s boundaries", boundary.Scope)
	}
	for _, grant := range boundary.Grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return invalidAccessBoundaryf("access grant identity is empty")
		}
		if grant.Origin != basetypes.AccessGrantOriginDeclaration && grant.Origin != basetypes.AccessGrantOriginConfiguration {
			return invalidAccessBoundaryf("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

// NormalizeAccessBoundaryRoot canonicalizes a project-relative boundary root.
func NormalizeAccessBoundaryRoot(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return "", invalidAccessBoundaryf("directory subtree boundary root is empty")
	}
	if isAccessRootMarker(value) {
		return normalizeAccessRootMarker(value)
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || isWindowsAbsolutePath(value) {
		return "", invalidAccessBoundaryf("directory subtree boundary root %q is absolute", value)
	}
	parts := strings.Split(value, "/")
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", invalidAccessBoundaryf("directory subtree boundary root %q contains parent path", value)
		default:
			clean = append(clean, part)
		}
	}
	if len(clean) == 0 {
		return ".", nil
	}
	return strings.Join(clean, "/"), nil
}

func validateIndexedBoundaryRoot(root string) error {
	if isAccessRootMarker(root) {
		return fmt.Errorf("%w: directory subtree boundary root %q", ErrAccessBoundaryMarker, root)
	}
	normalized, err := NormalizeAccessBoundaryRoot(root)
	if err != nil {
		return err
	}
	if normalized != root {
		return invalidAccessBoundaryf("directory subtree boundary root %q is not normalized", root)
	}
	return nil
}

func validateGrantInput(grants []basetypes.AccessGrant) error {
	for _, grant := range grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return invalidAccessBoundaryf("access grant identity is empty")
		}
		if grant.Origin != basetypes.AccessGrantOriginDeclaration && grant.Origin != basetypes.AccessGrantOriginConfiguration {
			return invalidAccessBoundaryf("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

func isAccessRootMarker(value string) bool {
	return value == basetypes.AccessRootCurrentModule || value == basetypes.AccessRootParentModule ||
		strings.HasPrefix(value, basetypes.AccessRootCratePrefix) || strings.HasPrefix(value, basetypes.AccessRootCurrentPrefix) || strings.HasPrefix(value, basetypes.AccessRootParentPrefix)
}

func normalizeAccessRootMarker(value string) (string, error) {
	switch {
	case value == basetypes.AccessRootCurrentModule, value == basetypes.AccessRootParentModule:
		return value, nil
	case strings.HasPrefix(value, basetypes.AccessRootCratePrefix), strings.HasPrefix(value, basetypes.AccessRootCurrentPrefix), strings.HasPrefix(value, basetypes.AccessRootParentPrefix):
		prefix, payload := splitAccessRootMarker(value)
		if payload == "" {
			return "", invalidAccessBoundaryf("access root marker %q has empty path", value)
		}
		normalized, err := NormalizeAccessBoundaryRoot(payload)
		if err != nil || normalized == "." {
			if err != nil {
				return "", err
			}
			return "", invalidAccessBoundaryf("access root marker %q has invalid path", value)
		}
		return prefix + normalized, nil
	default:
		return "", invalidAccessBoundaryf("unknown access root marker %q", value)
	}
}

func invalidAccessBoundaryf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrAccessBoundaryInvalid, fmt.Sprintf(format, args...))
}

func splitAccessRootMarker(value string) (string, string) {
	for _, prefix := range []string{basetypes.AccessRootCratePrefix, basetypes.AccessRootCurrentPrefix, basetypes.AccessRootParentPrefix} {
		if strings.HasPrefix(value, prefix) {
			return prefix, strings.TrimPrefix(value, prefix)
		}
	}
	return "", value
}

func isWindowsAbsolutePath(value string) bool {
	return len(value) >= 3 && ((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')) && value[1] == ':' && value[2] == '/'
}

func normalizeAccessGrants(grants []basetypes.AccessGrant) []basetypes.AccessGrant {
	seen := make(map[string]struct{}, len(grants))
	result := make([]basetypes.AccessGrant, 0, len(grants))
	for _, grant := range grants {
		grant.Identity = strings.TrimSpace(grant.Identity)
		key := string(grant.Origin) + "\x00" + grant.Identity
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, grant)
	}
	sort.Slice(result, func(left, right int) bool {
		if result[left].Origin != result[right].Origin {
			return result[left].Origin < result[right].Origin
		}
		return result[left].Identity < result[right].Identity
	})
	return result
}

func boundaryKey(boundary basetypes.AccessBoundaryFact) string {
	return strings.Join([]string{string(boundary.Scope), boundary.Root, boundary.Identity, string(boundary.Origin)}, "\x00")
}

func hasIncompleteBoundary(node *basetypes.Node) bool {
	for _, boundary := range AccessBoundaries(node) {
		if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
			return true
		}
	}
	return false
}
