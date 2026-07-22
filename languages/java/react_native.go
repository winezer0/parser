package java

import (
	"regexp"
	"strings"
)

// React Native JVM native-module support
// A Java native module is a class whose @ReactMethod-annotated methods can be called from JS
// The JS module name is the string returned by getName() (or overridden by @ReactModule(name=...))

var (
	javaClassDeclRe     = regexp.MustCompile(`\bclass\s+([A-Za-z_]\w*)`)
	javaGetNameReturnRe = regexp.MustCompile(`getName\s*\(\s*\)\s*\{[^{}]*return\s+"([^"]+)"`)
	javaReactModuleNmRe = regexp.MustCompile(`@ReactModule\s*\(\s*name\s*=\s*"([^"]+)"`)
)

// extractJavaRNModuleNames maps each class name to its JS module name exposed to React Native
// Resolution priority (later overrides): class name → getName() string return → @ReactModule(name=...)
func extractJavaRNModuleNames(src []byte) map[string]string {
	s := string(src)
	out := map[string]string{}
	prevEnd := 0
	for _, loc := range javaClassDeclRe.FindAllStringSubmatchIndex(s, -1) {
		className := s[loc[2]:loc[3]]
		module := className

		// Class body range (balanced braces) used for getName() check
		bodyOpen := strings.IndexByte(s[loc[1]:], '{')
		bodyEnd := len(s)
		if bodyOpen >= 0 {
			bodyOpen += loc[1]
			if e := javaMatchBrace(s, bodyOpen); e > bodyOpen {
				bodyEnd = e
				if m := javaGetNameReturnRe.FindStringSubmatch(s[bodyOpen:bodyEnd]); m != nil {
					module = m[1]
				}
			}
		}

		// @ReactModule(name=...) is in the annotation band before the class keyword
		bandStart := min(prevEnd, loc[0])
		if m := javaReactModuleNmRe.FindStringSubmatch(s[bandStart:loc[0]]); m != nil {
			module = m[1]
		}

		out[className] = module
		prevEnd = max(prevEnd, bodyEnd)
	}
	return out
}

// javaMatchBrace returns the index after the matching '}' for the '{' at openIdx
func javaMatchBrace(s string, openIdx int) int {
	if openIdx < 0 || openIdx >= len(s) || s[openIdx] != '{' {
		return -1
	}
	depth := 0
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// javaHasReactMethod checks if there is a @ReactMethod annotation
func javaHasReactMethod(annos []javaAnnotation) bool {
	for _, a := range annos {
		if a.name == "ReactMethod" {
			return true
		}
	}
	return false
}

// javaReactPropRe matches @ReactProp(name = "x")
var javaReactPropRe = regexp.MustCompile(`@ReactProp\s*\(\s*name\s*=\s*"([^"]+)"`)

// javaFabricManager discovered native view manager
type javaFabricManager struct {
	component string
	props     []string
	line      int
}

// extractJavaFabricManagers finds classes with @ReactProp methods (React Native view managers)
func extractJavaFabricManagers(src []byte, rnModules map[string]string) []javaFabricManager {
	s := string(src)
	propLocs := javaReactPropRe.FindAllStringSubmatchIndex(s, -1)
	if len(propLocs) == 0 {
		return nil
	}
	type span struct {
		name       string
		start, end int
	}
	var spans []span
	for _, loc := range javaClassDeclRe.FindAllStringSubmatchIndex(s, -1) {
		className := s[loc[2]:loc[3]]
		end := len(s)
		if bodyOpen := strings.IndexByte(s[loc[1]:], '{'); bodyOpen >= 0 {
			bodyOpen += loc[1]
			if e := javaMatchBrace(s, bodyOpen); e > bodyOpen {
				end = e
			}
		}
		spans = append(spans, span{name: className, start: loc[0], end: end})
	}
	classForOff := func(off int) (string, bool) {
		for _, sp := range spans {
			if off >= sp.start && off < sp.end {
				return sp.name, true
			}
		}
		return "", false
	}
	propsByClass := map[string][]string{}
	lineByClass := map[string]int{}
	var order []string
	for _, loc := range propLocs {
		cls, ok := classForOff(loc[0])
		if !ok {
			continue
		}
		if _, seen := propsByClass[cls]; !seen {
			order = append(order, cls)
			lineByClass[cls] = lineAt(src, loc[0])
		}
		propsByClass[cls] = append(propsByClass[cls], s[loc[2]:loc[3]])
	}
	var out []javaFabricManager
	for _, cls := range order {
		comp := cls
		if m := rnModules[cls]; m != "" {
			comp = m
		}
		out = append(out, javaFabricManager{
			component: comp,
			props:     propsByClass[cls],
			line:      lineByClass[cls],
		})
	}
	return out
}
