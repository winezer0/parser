package externalapi

// Header identifies one catalog-declared public include and its namespace.
type Header struct {
	Language    string
	Path        string
	PackagePath string
	Namespace   string
}

var catalogHeaders []Header

// LookupHeader requires an exact language and header path; local include resolution remains authoritative.
func LookupHeader(language, path string) (Header, bool) {
	for _, header := range catalogHeaders {
		if header.Language == language && header.Path == path {
			return header, true
		}
	}
	return Header{}, false
}
