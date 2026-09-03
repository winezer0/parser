package stdlib

func exactArityPtr(count int) *int {
	return intPtr(count)
}

func intPtr(value int) *int {
	return &value
}
