package lexical

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// Prepare builds the extraction-local query index from its authoritative snapshot.
func Prepare(result *basetypes.ExtractionResult) error {
	if result == nil {
		return fmt.Errorf("nil lexical extraction result")
	}
	index, err := New(result.LexicalSnapshot)
	if err != nil {
		return err
	}
	result.LexicalIndex = index
	return nil
}

// Encode validates a snapshot and returns its immutable wire representation.
func Encode(snapshot *basetypes.LexicalSnapshot) (string, error) {
	if snapshot == nil {
		return "", nil
	}
	if _, err := New(snapshot); err != nil {
		return "", err
	}
	wire, err := json.Marshal(snapshot)
	return string(wire), err
}

// Decode loads the file-node representation without sharing mutable input values.
func Decode(node *basetypes.Node) (*Index, error) {
	if node == nil || node.Meta[basetypes.MetaLexicalSnapshot] == nil {
		return nil, nil
	}
	wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string)
	if !ok || wire == "" {
		return nil, fmt.Errorf("invalid lexical snapshot in %s", node.FilePath)
	}
	var snapshot basetypes.LexicalSnapshot
	decoder := json.NewDecoder(strings.NewReader(wire))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&snapshot); err != nil {
		return nil, fmt.Errorf("decode lexical snapshot in %s: %w", node.FilePath, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("decode lexical snapshot in %s: trailing content", node.FilePath)
	}
	index, err := New(&snapshot)
	if err != nil {
		return nil, fmt.Errorf("validate lexical snapshot in %s: %w", node.FilePath, err)
	}
	return index, nil
}

// Persist attaches parser facts to the existing file-node persistence path.
func Persist(result *basetypes.ExtractionResult, fileNode *basetypes.Node) error {
	if result == nil {
		return fmt.Errorf("nil lexical extraction result")
	}
	if result.LexicalSnapshot == nil {
		return nil
	}
	if fileNode == nil || fileNode.Kind != basetypes.KindFile {
		return fmt.Errorf("lexical facts require a file node")
	}
	wire, err := Encode(result.LexicalSnapshot)
	if err != nil {
		return fmt.Errorf("persist lexical snapshot in %s: %w", fileNode.FilePath, err)
	}
	if fileNode.Meta == nil {
		fileNode.Meta = make(map[string]any)
	}
	fileNode.Meta[basetypes.MetaLexicalSnapshot] = wire
	return nil
}
