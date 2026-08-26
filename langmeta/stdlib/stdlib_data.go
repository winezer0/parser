package stdlib

import "github.com/winezer0/parser/basetypes"

// stdlibEntry defines a single language's standard-library prefix matching rules.
type stdlibEntry struct {
	Language string
	Prefixes []string
}

// stdlibSeparators are namespace separators used to bound exact-match comparisons.
var stdlibSeparators = []string{"/", ":", ".", "\\"}

// stdlibTable is the standard-library prefix matching rules table for all languages.
var stdlibTable = []stdlibEntry{
	{Language: basetypes.LanguageGo, Prefixes: []string{
		"archive/", "bufio/", "bytes/", "compress/", "container/", "context/",
		"crypto/", "database/", "debug/", "encoding/", "errors", "expvar/",
		"flag", "fmt", "go/", "hash/", "html/", "image/", "index/",
		"io", "log", "math/", "mime/", "net/", "os", "path/",
		"plugin/", "reflect", "regexp", "runtime/", "sort", "strconv",
		"strings", "sync", "syscall/", "testing/", "text/", "time", "time/",
		"unicode/", "unsafe",
	}},
	{Language: basetypes.LanguagePython, Prefixes: []string{
		"abc", "argparse", "array", "ast", "asyncio",
		"base64", "binascii", "bisect", "builtins", "bz2",
		"calendar", "collections", "concurrent", "contextlib", "copy",
		"csv", "ctypes", "dataclasses", "datetime", "decimal",
		"difflib", "dis", "enum", "errno", "fnmatch",
		"fractions", "functools", "gc", "getpass", "glob",
		"gzip", "hashlib", "heapq", "hmac", "html",
		"http", "importlib", "inspect", "io", "ipaddress",
		"itertools", "json", "logging", "lzma", "math",
		"mmap", "multiprocessing", "operator", "os", "pathlib",
		"pickle", "platform", "pprint", "queue", "random",
		"re", "secrets", "select", "shlex", "shutil",
		"signal", "socket", "sqlite3", "ssl", "stat",
		"statistics", "string", "struct", "subprocess", "sys",
		"tempfile", "textwrap", "threading", "time", "timeit",
		"traceback", "types", "typing", "unittest", "urllib",
		"uuid", "warnings", "weakref", "xml", "zipfile",
		"zlib", "zoneinfo",
	}},
	{Language: basetypes.LanguageJavaScript, Prefixes: []string{
		"assert", "async_hooks", "buffer", "child_process",
		"cluster", "console", "constants", "crypto",
		"dgram", "diagnostics_channel", "dns", "domain",
		"events", "fs", "http", "http2", "https",
		"inspector", "module", "net", "os", "path",
		"perf_hooks", "process", "punycode", "querystring",
		"readline", "repl", "stream", "string_decoder",
		"sys", "timers", "tls", "trace_events", "tty",
		"url", "util", "v8", "vm", "wasi",
		"worker_threads", "zlib",
	}},
	{Language: basetypes.LanguageTypeScript, Prefixes: []string{
		"node:", "@types/node",
	}},
	{Language: basetypes.LanguageJava, Prefixes: []string{
		"java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.",
	}},
	{Language: basetypes.LanguageKotlin, Prefixes: []string{
		"java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.",
	}},
	{Language: basetypes.LanguageScala, Prefixes: []string{
		"java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.",
	}},
	{Language: basetypes.LanguageCSharp, Prefixes: []string{
		"System", "Microsoft.", "mscorlib", "netstandard",
	}},
	{Language: basetypes.LanguageFSharp, Prefixes: []string{
		"System", "Microsoft.", "mscorlib", "netstandard",
	}},
	{Language: basetypes.LanguageRust, Prefixes: []string{
		"std", "core", "alloc", "proc_macro", "test",
	}},
	{Language: basetypes.LanguageRuby, Prefixes: []string{
		"English", "Set", "Date", "JSON", "URI", "ERB", "FileUtils",
		"Pathname", "Tempfile", "StringIO", "YAML", "OpenSSL", "Socket",
		"WEBrick", "Rake", "RDoc", "RbConfig", "CGI", "Benchmark",
		"Logger", "Monitor", "OptionParser", "OStruct", "PP", "PrettyPrint",
		"PStore", "Readline", "Resolv", "Rinda", "Ripper", "Timeout",
		"Tracer", "WeakRef",
	}},
	{Language: basetypes.LanguageDart, Prefixes: []string{
		"dart:",
	}},
	{Language: basetypes.LanguageCpp, Prefixes: []string{
		"std::", "boost::", "cstdlib", "stdlib.h",
	}},
	{Language: basetypes.LanguagePHP, Prefixes: []string{
		"\\",
	}},
	{Language: basetypes.LanguageSwift, Prefixes: []string{
		"Swift", "Foundation", "Dispatch", "XCTest",
	}},
}
