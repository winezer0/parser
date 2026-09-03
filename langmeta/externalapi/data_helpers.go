package externalapi

import "github.com/winezer0/parser/basetypes"

func exactArity(count int) *basetypes.ArityRange {
	value := basetypes.ExactArity(count)
	return &value
}

func arityRange(min, max int) *basetypes.ArityRange {
	var maximum *int
	if max >= min {
		maximum = &max
	}
	value, err := basetypes.NewArityRange(min, maximum)
	if err != nil {
		panic(err)
	}
	return &value
}
