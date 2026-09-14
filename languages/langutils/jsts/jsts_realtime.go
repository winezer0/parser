package jsts

import (
	"regexp"

	"github.com/winezer0/parser/languages/langutils/srcutils"
)

var (
	jsWebSocketCtorRe   = regexp.MustCompile(`new\s+WebSocket\s*\(\s*[` + "`" + `'"]?([^` + "`" + `'",)\s]*)`)
	jsEventSourceCtorRe = regexp.MustCompile(`new\s+(?:Reconnecting)?EventSource\s*\(\s*[` + "`" + `'"]?([^` + "`" + `'",)\s]*)`)
)

type PubsubEvent struct {
	Role      string
	Transport string
	Topic     string
	Method    string
	Line      int
}

const (
	PubsubRoleSubscribe = "subscribe"
	TransportWebSocket  = "websocket"
	TransportSSE        = "sse"
)

func DetectJSRealtimeEvents(src []byte) []PubsubEvent {
	s := string(src)
	var out []PubsubEvent
	collect := func(transport string, re *regexp.Regexp) {
		for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
			topic := "connection"
			if m[2] >= 0 && m[3] > m[2] {
				if arg := s[m[2]:m[3]]; arg != "" {
					topic = arg
				}
			}
			out = append(out, PubsubEvent{
				Role:      PubsubRoleSubscribe,
				Transport: transport,
				Topic:     topic,
				Method:    "new " + transport,
				Line:      srcutils.LineAt(src, m[0]),
			})
		}
	}
	collect(TransportWebSocket, jsWebSocketCtorRe)
	collect(TransportSSE, jsEventSourceCtorRe)
	return out
}
