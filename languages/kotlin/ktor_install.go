package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	ktorInstallName         = "install"
	ktorInstallImport       = "io.ktor.server.application.install"
	ktorApplicationWildcard = "io.ktor.server.application.*"
	ktorImportHeader        = "import_header"
	ktorImportKeyword       = "import"
	ktorCallExpression      = "call_expression"
	ktorSimpleIdentifier    = "simple_identifier"
	ktorLambdaLiteral       = "lambda_literal"
	ktorFunctionBody        = "function_body"
)

// applyKtorInstallations retains plugin registrations in enclosing application or routing DSL scopes.
func applyKtorInstallations(route *basetypes.Node, call *sitter.Node, src []byte, root *sitter.Node) {
	if !ktorInstallImported(root, src) {
		return
	}
	var participants []basetypes.RouteParticipant
	walkKtorNodes(root, func(node *sitter.Node) bool {
		if node.Type() != ktorCallExpression || !ktorInstallCall(node, src) {
			return true
		}
		scope := ktorInstallationScope(node)
		if scope == nil || call.StartByte() < scope.StartByte() || call.EndByte() > scope.EndByte() {
			return true
		}
		args := ktorCallArguments(node)
		if args == nil || args.NamedChildCount() == 0 {
			return true
		}
		argument := args.NamedChild(0)
		participants = append(participants, basetypes.RouteParticipant{
			Expression: argument.Content(src), Phase: ktorInstallName, Kind: basetypes.RouteParticipantCandidate,
			Role: basetypes.RouteParticipantRoleMiddleware, Origin: basetypes.OriginASTInferred,
			Line: basetypes.SourceLineFromTreeSitterRow(argument.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column),
		})
		return true
	})
	graphrelations.AppendRouteParticipants(route.Meta, participants)
}

// ktorInstallImported requires the actual application install extension import.
func ktorInstallImported(root *sitter.Node, src []byte) bool {
	found := false
	walkKtorNodes(root, func(node *sitter.Node) bool {
		if node.Type() == ktorImportHeader {
			text := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(node.Content(src)), ktorImportKeyword))
			found = found || text == ktorInstallImport || text == ktorApplicationWildcard
		}
		return true
	})
	return found
}

// ktorInstallCall selects an unqualified install call without guessing receiver dispatch.
func ktorInstallCall(node *sitter.Node, src []byte) bool {
	child := node.NamedChild(0)
	return child != nil && child.Type() == ktorSimpleIdentifier && child.Content(src) == ktorInstallName
}

// ktorInstallationScope finds the lexical DSL scope owning a plugin registration.
func ktorInstallationScope(node *sitter.Node) *sitter.Node {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == ktorLambdaLiteral || parent.Type() == ktorFunctionBody {
			return parent
		}
	}
	return nil
}
