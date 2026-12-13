package common

import (
	"strconv"
	"strings"
)

type Int int

func (i *Int) UnmarshalJSON(data []byte) error {
	n, _ := strconv.Atoi(strings.Trim(string(data), `"`))
	*i = Int(n)
	return nil
}

type Bool bool

func (b *Bool) UnmarshalJSON(data []byte) error {
	value := strings.Trim(string(data), `"`)
	*b = value == "true" || value == "1"
	return nil
}
