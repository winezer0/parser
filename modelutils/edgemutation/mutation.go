// Package edgemutation validates and copies atomic graph edge mutations.
package edgemutation

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/graphcopy"
)

// Prepare validates a mutation and returns a caller-independent copy.
func Prepare(mutation basetypes.EdgeMutation) (basetypes.EdgeMutation, error) {
	prepared := basetypes.EdgeMutation{
		Replacements: make([]basetypes.EdgeReplacement, len(mutation.Replacements)),
		RemoveKeys:   append([]basetypes.EdgeKey(nil), mutation.RemoveKeys...),
		UpsertEdges:  cloneEdges(mutation.UpsertEdges),
	}
	for index, replacement := range mutation.Replacements {
		prepared.Replacements[index] = basetypes.EdgeReplacement{
			OldKey: replacement.OldKey,
			New:    graphcopy.CloneEdge(replacement.New),
		}
	}
	if err := Validate(prepared); err != nil {
		return basetypes.EdgeMutation{}, err
	}
	return prepared, nil
}

// Validate rejects structurally ambiguous mutations before storage is touched.
func Validate(mutation basetypes.EdgeMutation) error {
	oldKeys := make(map[basetypes.EdgeKey]struct{}, len(mutation.Replacements)+len(mutation.RemoveKeys))
	for _, replacement := range mutation.Replacements {
		if err := registerOldKey(oldKeys, replacement.OldKey); err != nil {
			return err
		}
		if err := validateNewEdge(replacement.New); err != nil {
			return err
		}
	}
	for _, key := range mutation.RemoveKeys {
		if err := registerOldKey(oldKeys, key); err != nil {
			return err
		}
	}
	for _, edge := range mutation.UpsertEdges {
		if err := validateNewEdge(edge); err != nil {
			return err
		}
	}
	return nil
}

// NewEdges returns all replacement and upsert values for write validation.
func NewEdges(mutation basetypes.EdgeMutation) []*basetypes.Edge {
	edges := make([]*basetypes.Edge, 0, len(mutation.Replacements)+len(mutation.UpsertEdges))
	for _, replacement := range mutation.Replacements {
		edges = append(edges, replacement.New)
	}
	return append(edges, mutation.UpsertEdges...)
}

// OldKeys returns replacement and independent removal identities in validation order.
func OldKeys(mutation basetypes.EdgeMutation) []basetypes.EdgeKey {
	keys := make([]basetypes.EdgeKey, 0, len(mutation.Replacements)+len(mutation.RemoveKeys))
	for _, replacement := range mutation.Replacements {
		keys = append(keys, replacement.OldKey)
	}
	return append(keys, mutation.RemoveKeys...)
}

func cloneEdges(edges []*basetypes.Edge) []*basetypes.Edge {
	cloned := make([]*basetypes.Edge, len(edges))
	for index, edge := range edges {
		cloned[index] = graphcopy.CloneEdge(edge)
	}
	return cloned
}

func registerOldKey(seen map[basetypes.EdgeKey]struct{}, key basetypes.EdgeKey) error {
	if key.From == "" || key.To == "" || key.Kind == "" {
		return fmt.Errorf("edge mutation contains incomplete old key")
	}
	if _, duplicate := seen[key]; duplicate {
		return fmt.Errorf("edge mutation contains duplicate old key for %q", key.From)
	}
	seen[key] = struct{}{}
	return nil
}

func validateNewEdge(edge *basetypes.Edge) error {
	if edge == nil {
		return fmt.Errorf("edge mutation contains nil new edge")
	}
	key := basetypes.EdgeKeyOf(edge)
	if key.From == "" || key.To == "" || key.Kind == "" {
		return fmt.Errorf("edge mutation contains incomplete new edge")
	}
	return nil
}
