package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageGo,
		"archive/", "bufio/", "bytes/", "compress/", "container/", "context/",
		"crypto/", "database/", "debug/", "encoding/", "errors", "expvar/", "flag",
		"fmt", "go/", "hash/", "html/", "image/", "index/", "io", "log", "math/",
		"mime/", "net/", "os", "path/", "plugin/", "reflect", "regexp", "runtime/",
		"sort", "strconv", "strings", "sync", "syscall/", "testing/", "text/", "time",
		"time/", "unicode/", "unsafe")
}
