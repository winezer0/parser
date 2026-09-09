package endpoints

import "strconv"

func nonEmptyString(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func intKey(value int) string {
	return strconv.Itoa(value)
}
