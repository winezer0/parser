package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguagePython,
		"abc", "argparse", "array", "ast", "asyncio", "base64", "binascii", "bisect", "builtins",
		"bz2", "calendar", "collections", "concurrent", "contextlib", "copy", "csv", "ctypes",
		"dataclasses", "datetime", "decimal", "difflib", "dis", "enum", "errno", "fnmatch",
		"fractions", "functools", "gc", "getpass", "glob", "gzip", "hashlib", "heapq", "hmac",
		"html", "http", "importlib", "inspect", "io", "ipaddress", "itertools", "json", "logging",
		"lzma", "math", "mmap", "multiprocessing", "operator", "os", "pathlib", "pickle", "platform",
		"pprint", "queue", "random", "re", "secrets", "select", "shlex", "shutil", "signal", "socket",
		"sqlite3", "ssl", "stat", "statistics", "string", "struct", "subprocess", "sys", "tempfile",
		"textwrap", "threading", "time", "timeit", "traceback", "types", "typing", "unittest", "urllib",
		"uuid", "warnings", "weakref", "xml", "zipfile", "zlib", "zoneinfo")
}
