package rust

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var actixResourceRouteRe = regexp.MustCompile(`(?s)web::resource\(\s*["']([^"']+)["']\s*\)(?P<chain>.*?)\.route\(\s*web::(get|post|put|delete|patch|head|options)\s*\(\s*\)\s*\.to\(\s*([A-Za-z_]\w*(?:::[A-Za-z_]\w+)*)\s*\)`)

// emitActixBuilderRoutes extracts Actix resource route builders from source text.
func (h *RustHandler) emitActixBuilderRoutes(src []byte, em *tsemitter.NodeEmitter, functionBodies *functions.FunctionBodyIndex) {
	text := string(src)
	for _, match := range actixResourceRouteRe.FindAllStringSubmatchIndex(text, -1) {
		if len(match) < 10 {
			continue
		}
		path := text[match[2]:match[3]]
		method := strings.ToUpper(text[match[6]:match[7]])
		handler := text[match[8]:match[9]]
		line := srcutils.LineAt(src, match[0])
		callerID := functionBodies.FindEnclosingFuncAtByte(uint32(match[0]))
		if callerID == "" || path == "" || !strings.HasPrefix(path, "/") {
			continue
		}
		canonical, _ := graphrelations.NormalizeRoutePath(path)
		contractID := graphrelations.BuildContractID("http", method, canonical)
		emitRustRouteEvent(canonical, method, contractID, callerID, line, basetypes.FrameworkActix, handler, em)
	}
}
