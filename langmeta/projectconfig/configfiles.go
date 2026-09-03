package projectconfig

// ConfigFiles returns the list of known project-root marker files.
func ConfigFiles() []string {
	return append([]string(nil), configFiles...)
}
