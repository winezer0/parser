// Package detect provides programming-language detection based on file content and path.
//
// This package encapsulates the core language-identification logic, including:
//   - static extension-to-language mapping
//   - shebang interpreter-line parsing
//   - ambiguous-extension content probing (.h, .m, .xml, etc.)
//   - language-specific marker detection (Objective-C, C++, MATLAB, etc.)
//
// Design goals:
//   - independent of the parser core package to avoid circular dependencies
//   - pure-function interface, stateless and concurrency-safe
//   - supports incremental extension of new language-detection rules
//
// Unified entry point:
//   - DetectFile(filePath, content) — determines language from path + content, fully replacing
//     equivalent functions in various callers.
package detect

import (
	"bytes"
	"path"
	"path/filepath"
	"strings"
)

// DetectFile determines the programming language from both file path and content. It is the
// package's unified high-level entry point.
//
// Detection priority:
//  1. Exact full file name match (e.g. "Makefile", "Dockerfile")
//  2. Compound extension (e.g. .blade.php, .html.erb), tried before single extension
//  3. Single file extension static mapping (e.g. .go, .py); for the three ambiguous extensions
//     .h, .m, additional content probing is performed
//  4. First-line #! interpreter line (e.g. #!/usr/bin/env python3)
//
// Parameter filePath is the file path; content is the file content bytes (nil allowed).
// Returns (language name, true) or ("", false).
//
// Note: DetectFile uses the package's built-in static mappings (independent of tsmgr.Registry).
// It only inspects file-name/extension features and content features; it does not query the
// externally registered extractor table.
func DetectFile(filePath string, content []byte) (string, bool) {
	base := filepath.Base(filePath)
	// 1. Exact full file name match.
	if lang, ok := exactFileNames[base]; ok {
		return lang, true
	}
	// 2. Compound extension.
	if idx := strings.LastIndex(base, "."); idx > 0 {
		if prev := strings.LastIndex(base[:idx], "."); prev >= 0 {
			if lang, ok := extToLang[base[prev:]]; ok {
				return lang, true
			}
		}
	}
	// 3. Single extension static mapping.
	ext := filepath.Ext(filePath)
	if lang, ok := extToLang[ext]; ok {
		if refined, refok := DetectAmbiguousExt(ext, content); refok {
			return refined, true
		}
		return lang, true
	}
	if ext != "" {
		if refined, refok := DetectAmbiguousExt(ext, content); refok {
			return refined, true
		}
	}
	// 4. Extension unrecognized; parse the #! interpreter line.
	if lang, ok := DetectShebang(content); ok {
		return lang, true
	}
	return "", false
}

// DetectShebang parses the #! script-interpreter line at the head of a file and matches the
// corresponding programming language by interpreter name.
//
// Supports several common formats:
//  1. Direct interpreter path (e.g. #!/bin/bash)
//  2. Indirect invocation via env (e.g. #!/usr/bin/env python3), compatible with env -S,
//     environment-variable assignment, and other parameter formats
//  3. Recognizes versioned interpreter names (e.g. python3.11)
//
// Returns ("", false) when no interpreter line is present or the interpreter is unrecognized.
func DetectShebang(content []byte) (string, bool) {
	b := bytes.TrimPrefix(content, []byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM
	if len(b) < 2 || b[0] != '#' || b[1] != '!' {
		return "", false
	}
	line := b[2:]
	if nl := bytes.IndexByte(line, '\n'); nl >= 0 {
		line = line[:nl]
	}
	fields := strings.Fields(string(line))
	if len(fields) == 0 {
		return "", false
	}
	interp := strings.ToLower(path.Base(fields[0]))
	if interp == "env" {
		// `#!/usr/bin/env [-S] [VAR=val] interp` — the real
		// interpreter is the first token that is neither an env flag
		// nor a NAME=VALUE assignment.
		interp = ""
		for _, f := range fields[1:] {
			if strings.HasPrefix(f, "-") || strings.Contains(f, "=") {
				continue
			}
			interp = strings.ToLower(path.Base(f))
			break
		}
		if interp == "" {
			return "", false
		}
	}

	// Prefer exact interpreter-name match.
	if lang, ok := shebangInterpreters[interp]; ok {
		return lang, true
	}

	// Strip the version suffix and match again (compatible with versioned names like python3.11, perl5).
	if lang, ok := shebangInterpreters[trimInterpVersion(interp)]; ok {
		return lang, true
	}
	return "", false
}

// DetectAmbiguousExt performs content probing on ambiguous file extensions to precisely
// distinguish the specific language.
//
// Parameter ext is the file extension with leading dot.
// Returns (language name, true) when probing succeeds and a specific language is determined.
// Returns ("", false) when the extension is unambiguous or content is inconclusive; the caller
// should fall back to the extension's default mapped language.
//
// Currently supported ambiguous extensions:
//   - .h  → C / C++ / Objective-C header
//   - .m  → Objective-C / MATLAB / Mathematica source
//   - .xml → MyBatis mapper / Spring beans XML
func DetectAmbiguousExt(ext string, content []byte) (string, bool) {
	if len(content) == 0 {
		return "", false
	}
	probe := content
	if len(probe) > sniffPrefixCap {
		probe = probe[:sniffPrefixCap]
	}
	switch strings.ToLower(ext) {
	case ".h":
		// C / C++ / Objective-C header.
		if hasObjCMarkers(probe) {
			return "objc", true
		}
		if hasCppMarkers(probe) {
			return "cpp", true
		}
	case ".m":
		// Objective-C / MATLAB / Mathematica source.
		if hasObjCMarkers(probe) {
			return "objc", true
		}
		if hasMatlabMarkers(probe) {
			return "matlab", true
		}
		if hasMathematicaMarkers(probe) {
			return "mathematica", true
		}
	case ".xml":
		// A MyBatis mapper / Spring beans XML routes to its specific
		// extractor; every other .xml keeps the generic "xml" default.
		if hasMyBatisMapperMarkers(probe) {
			return "mybatis", true
		}
		if hasSpringBeansMarkers(probe) {
			return "spring", true
		}
	}
	return "", false
}

// hasMyBatisMapperMarkers reports whether the XML content is a MyBatis mapper file.
// Detection basis: contains the <mapper root tag, or declares the MyBatis Mapper DTD doctype.
func hasMyBatisMapperMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("<mapper")) || bytes.Contains(b, []byte("mybatis.org//DTD Mapper"))
}

// hasSpringBeansMarkers reports whether the content is a Spring container-configuration XML file.
// Detection basis: contains the Spring Beans namespace URI, or has both <beans> and <bean> tags.
func hasSpringBeansMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("springframework.org/schema/beans")) ||
		(bytes.Contains(b, []byte("<beans")) && bytes.Contains(b, []byte("<bean")))
}

// hasObjCMarkers detects Objective-C-specific syntax markers in the content.
func hasObjCMarkers(b []byte) bool {
	for _, m := range []string{
		"@interface", "@implementation", "@protocol", "@property", "#import ",
	} {
		if bytes.Contains(b, []byte(m)) {
			return true
		}
	}
	return false
}

// hasCppMarkers detects C++-unique syntax in the content, used to distinguish whether a .h
// header is C or C++.
func hasCppMarkers(b []byte) bool {
	for _, m := range []string{
		"::", "namespace ", "template<", "template <",
		"public:", "private:", "protected:", "virtual ",
		"nullptr", "constexpr",
	} {
		if bytes.Contains(b, []byte(m)) {
			return true
		}
	}
	return false
}

// hasMatlabMarkers detects whether the content is MATLAB code.
// Detection basis: contains a classdef class definition, or a function definition line
// starting with "function".
func hasMatlabMarkers(b []byte) bool {
	if bytes.Contains(b, []byte("classdef ")) {
		return true
	}
	for _, line := range bytes.Split(b, []byte("\n")) {
		t := bytes.TrimLeft(line, " \t")
		if bytes.HasPrefix(t, []byte("function ")) || bytes.HasPrefix(t, []byte("function[")) {
			return true
		}
	}
	return false
}

// hasMathematicaMarkers detects whether the content is Mathematica (Wolfram Language) code/package.
// Uses conservative matching: recognizes the BeginPackage[ directive or (* :: -style cell markers,
// which avoids false positives from C-style pointer notation like (*ptr).
func hasMathematicaMarkers(b []byte) bool {
	return bytes.Contains(b, []byte("BeginPackage[")) ||
		bytes.Contains(b, []byte("(* ::")) ||
		bytes.Contains(b, []byte("(*::"))
}

// trimInterpVersion strips trailing version-number suffixes from an interpreter name.
// Example: python3.11 → python, ruby2 → ruby.
func trimInterpVersion(interp string) string {
	end := len(interp)
	for end > 0 {
		c := interp[end-1]
		if (c >= '0' && c <= '9') || c == '.' {
			end--
			continue
		}
		break
	}
	return interp[:end]
}
