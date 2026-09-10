package frameworks

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgededup"
	"github.com/winezer0/parser/tsemitter"
)

// Framework-provided identifier suppression and template handler mining

func frameworkIdentSet(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

var frameworkSuppressionSets = map[string]map[string]bool{
	"vue": frameworkIdentSet(
		"defineProps", "defineEmits", "defineExpose", "defineOptions",
		"defineModel", "defineSlots", "withDefaults", "useAttrs", "useSlots",
		"useFetch", "useAsyncData", "useLazyFetch", "useState", "useRoute",
		"useRouter", "useRuntimeConfig", "useHead", "useSeoMeta", "useNuxtApp",
		"useCookie", "useRequestHeaders", "navigateTo", "definePageMeta",
		"defineNuxtConfig", "defineEventHandler",
	),
	"svelte": frameworkIdentSet(
		"$state", "$derived", "$effect", "$props", "$bindable", "$inspect", "$host",
		"onMount", "onDestroy", "beforeUpdate", "afterUpdate", "tick",
	),
	"astro": frameworkIdentSet("Astro", "Fragment"),
}

var frameworkImportPrefixes = map[string][]string{
	"svelte": {"$app/", "$env/", "$lib/", "svelte", "@sveltejs/"},
	"vue":    {"#imports", "#app", "nuxt/"},
	"astro":  {"astro:", "#imports"},
}

// SuppressFrameworkIdents delete frame macro/automatically import edges
func SuppressFrameworkIdents(result *basetypes.ExtractionResult, lang string) {
	set := frameworkSuppressionSets[lang]
	prefixes := frameworkImportPrefixes[lang]
	if len(set) == 0 && len(prefixes) == 0 {
		return
	}
	kept := result.Edges[:0]
	for _, e := range result.Edges {
		if e == nil {
			continue
		}
		switch e.Kind {
		case basetypes.EdgeCalls, basetypes.EdgeReferences, basetypes.EdgeInstantiates, basetypes.EdgeReads:
			if basetypes.IsUnresolvedTarget(e.To) && set[basetypes.UnresolvedName(e.To)] {
				continue
			}
		case basetypes.EdgeImports:
			if basetypes.IsUnresolvedTarget(e.To) {
				name := basetypes.UnresolvedName(e.To)
				if hasAnyPrefix(name, prefixes) {
					continue
				}
			}
		}
		kept = append(kept, e)
	}
	result.Edges = kept
	edgededup.Normalize(result)
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

var (
	vueHandlerRe    = regexp.MustCompile(`(?:@|v-on:)[\w-]+\s*=\s*"(\w+)"`)
	svelteHandlerRe = regexp.MustCompile(`on:?[\w-]+\s*=\s*\{\s*(\w+)`)
	templateBlockRe = regexp.MustCompile(`(?s)<template[^>]*>(.*?)</template>`)
)

// MineTemplateHandlers emit template event handlers referencing edges
func MineTemplateHandlers(src []byte, componentID, lang string, em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	filePath := em.FilePath
	result := em.Result
	var re *regexp.Regexp
	switch lang {
	case "svelte":
		re = svelteHandlerRe
	case "astro":
		return
	default:
		re = vueHandlerRe
	}

	funcByName := map[string]string{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod {
			if _, ok := funcByName[n.Name]; !ok {
				funcByName[n.Name] = n.ID
			}
		}
	}

	tmpl := templateBlockRe.ReplaceAllFunc(src, blankPreservingNewlines)
	seen := map[string]bool{}
	for _, m := range re.FindAllSubmatchIndex(tmpl, -1) {
		handler := string(tmpl[m[2]:m[3]])
		if handler == "" || seen[handler] {
			continue
		}
		seen[handler] = true
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: handler, IsResolved: false}
		origin := basetypes.OriginTextMatched
		if id, ok := funcByName[handler]; ok {
			toNode = basetypes.ToNode{ID: id, IsResolved: true}
			origin = basetypes.OriginASTResolved
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: componentID, To: toNode, Kind: basetypes.EdgeReferences,
			SourceFile: filePath, Line: 1 + strings.Count(string(tmpl[:m[0]]), "\n"),
			Origin: origin, Vias: []string{basetypes.ViaTemplateHandler},
			Meta: map[string]any{basetypes.MetaRefContext: basetypes.RefContextCallback},
		}))
	}
}

func blankPreservingNewlines(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		if c == '\n' {
			out[i] = '\n'
		} else {
			out[i] = ' '
		}
	}
	return out
}

// ApplyFrameworkTemplatePasses runs the framework template processing pass
func ApplyFrameworkTemplatePasses(src []byte, componentID, lang string, em *tsemitter.NodeEmitter) {
	if em == nil {
		return
	}
	SuppressFrameworkIdents(em.Result, lang)
	MineTemplateHandlers(src, componentID, lang, em)
}
