package langutils

import (
	"path/filepath"
	"regexp"
	"strings"
)

var reMochaTDD = regexp.MustCompile(`(?m)^\s*(suite|suiteSetup|suiteTeardown)\s*\(`)

func DetectJSTSTestRunner(filePath string, src []byte, importPaths []string) string {
	for _, raw := range importPaths {
		p := strings.Trim(raw, "\"'`")
		switch {
		case p == "bun:test":
			return "bun-test"
		case p == "vitest" || strings.HasPrefix(p, "vitest/"):
			return "vitest"
		case p == "@playwright/test" || strings.HasPrefix(p, "@playwright/test/"):
			return "playwright"
		case p == "cypress" || strings.HasPrefix(p, "cypress/"):
			return "cypress"
		case p == "node:test" || strings.HasPrefix(p, "node:test/"):
			return "node-test"
		case p == "@jest/globals" || strings.HasPrefix(p, "@jest/globals/"),
			p == "jest" || strings.HasPrefix(p, "jest/"),
			p == "jest-mock", p == "ts-jest", p == "babel-jest",
			p == "@types/jest":
			return "jest"
		case p == "mocha" || strings.HasPrefix(p, "mocha/"),
			p == "@types/mocha", p == "mochawesome":
			return "mocha"
		}
	}
	if looksLikeJSTestFile(filePath) && reMochaTDD.Match(src) {
		return "mocha"
	}
	return ""
}

func looksLikeJSTestFile(p string) bool {
	if p == "" {
		return false
	}
	slash := filepath.ToSlash(p)
	for _, marker := range []string{"/__tests__/", "/tests/", "/test/", "/spec/"} {
		if strings.Contains(slash, marker) {
			return true
		}
	}
	if strings.HasPrefix(slash, "tests/") || strings.HasPrefix(slash, "test/") || strings.HasPrefix(slash, "spec/") {
		return true
	}
	base := filepath.Base(slash)
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".ts", ".tsx", ".js", ".jsx", ".mts", ".cts", ".mjs", ".cjs":
		stem := strings.TrimSuffix(base, ext)
		return strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, ".spec")
	}
	return false
}
