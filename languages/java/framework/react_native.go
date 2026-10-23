package framework

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

// React Native JVM native-module support
// A Java native module is a class whose @ReactMethod-annotated methods can be called from JS
// The JS module name is the string returned by getName() (or overridden by @ReactModule(name=...))

var (
	javaClassDeclRe     = regexp.MustCompile(`\bclass\s+([A-Za-z_]\w*)`)
	javaGetNameReturnRe = regexp.MustCompile(`getName\s*\(\s*\)\s*\{[^{}]*return\s+"([^"]+)"`)
	javaReactModuleNmRe = regexp.MustCompile(`@ReactModule\s*\(\s*name\s*=\s*"([^"]+)"`)
)

// NativeModuleNames maps each class name to its JS module name exposed to React Native
// Resolution priority (later overrides): class name → getName() string return → @ReactModule(name=...)
func NativeModuleNames(src []byte) map[string]string {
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
				module = nativeGetterName(s[bodyOpen:bodyEnd], module)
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
			lineByClass[cls] = srcutils.LineAt(src, loc[0])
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

// EmitFabricManagers emits discovered React Native view managers and their properties.
func EmitFabricManagers(em *tsemitter.NodeEmitter, src []byte, rnModules map[string]string) {
	for _, fm := range extractJavaFabricManagers(src, rnModules) {
		emitJavaFabricManager(em, fm)
	}
}

// emitJavaFabricManager emits one discovered native view manager.
func emitJavaFabricManager(em *tsemitter.NodeEmitter, fm javaFabricManager) {
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       "fabric:" + fm.component,
			NodeKind:   basetypes.KindType,
			StartLine:  fm.line,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaFabricComponent: fm.component, basetypes.MetaFabricNative: "java"}
	if len(fm.props) > 0 {
		meta[basetypes.MetaFabricProps] = fm.props
	}
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindType, Name: fm.component,
		FilePath: em.FilePath, StartLine: fm.line, EndLine: fm.line,
		Language: basetypes.LanguageJava, Meta: meta,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: fm.line}))
}

// nativeGetterName reads a literal getName return within one class body.
func nativeGetterName(body, fallback string) string {
	if match := javaGetNameReturnRe.FindStringSubmatch(body); match != nil {
		return match[1]
	}
	return fallback
}
