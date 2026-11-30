package docs

// UTF8Prefix returns at most maxBytes of text without splitting a UTF-8 encoding.
// Non-positive budgets return an empty string. Valid UTF-8 input remains valid;
// invalid input is not validated or repaired, and bytes inside the prefix remain unchanged.
func UTF8Prefix(text string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(text) <= maxBytes {
		return text
	}
	cut := maxBytes
	for cut > 0 && (text[cut]&0xC0) == 0x80 {
		cut--
	}
	return text[:cut]
}
