package serial

import (
	"errors"
	"strings"
)

// ErrInvalidRomanNumeral is returned when a roman numeral is empty or non-canonical.
var ErrInvalidRomanNumeral = errors.New("serial: invalid roman numeral")

var romanTable = []struct {
	value  int
	symbol string
}{
	{value: 1000, symbol: "m"},
	{value: 900, symbol: "cm"},
	{value: 500, symbol: "d"},
	{value: 400, symbol: "cd"},
	{value: 100, symbol: "c"},
	{value: 90, symbol: "xc"},
	{value: 50, symbol: "l"},
	{value: 40, symbol: "xl"},
	{value: 10, symbol: "x"},
	{value: 9, symbol: "ix"},
	{value: 5, symbol: "v"},
	{value: 4, symbol: "iv"},
	{value: 1, symbol: "i"},
}

var romanDigits = map[byte]int{
	'i': 1, 'v': 5, 'x': 10, 'l': 50, 'c': 100, 'd': 500, 'm': 1000,
}

// GenerateName converts index into a name of the form ${name}.${number},
// where the cycle position selects the name and the cycle round is rendered
// as a lowercase roman numeral, e.g. a.i, b.i, c.i, a.ii ...
// It returns "" if the name list is not registered or index is negative.
func GenerateName(index int) string {
	mu.RLock()
	defer mu.RUnlock()

	if !registered || index < 0 {
		return ""
	}

	return nameList[index%len(nameList)] + "." + toRoman(index/len(nameList)+1)
}

// ParseName translates a name of the form ${name}.${number} back into its
// index. It returns -1 if the name is malformed or not registered.
func ParseName(name string) int {
	mu.RLock()
	defer mu.RUnlock()

	if !registered {
		return -1
	}

	prefix, numeral, cut := strings.Cut(name, ".")
	if !cut || strings.Contains(numeral, ".") {
		return -1
	}

	position, exists := nameIndex[prefix]
	if !exists {
		return -1
	}

	number, err := fromRoman(strings.ToLower(numeral))
	if err != nil {
		return -1
	}

	return (number-1)*len(nameList) + position
}

// toRoman renders n (n >= 1) as a lowercase roman numeral.
func toRoman(n int) string {
	for _, entry := range romanTable {
		if n >= entry.value {
			return entry.symbol + toRoman(n-entry.value)
		}
	}

	return ""
}

// fromRoman parses a canonical lowercase roman numeral.
func fromRoman(s string) (int, error) {
	total, err := sumRomanDigits(s)
	if err != nil {
		return 0, err
	}

	if total < 1 || toRoman(total) != s {
		return 0, ErrInvalidRomanNumeral
	}

	return total, nil
}

// sumRomanDigits sums the roman digits in s from left to right,
// honoring subtractive notation (a smaller digit before a larger one).
func sumRomanDigits(s string) (int, error) {
	if s == "" {
		return 0, nil
	}

	current, valid := romanDigits[s[0]]
	if !valid {
		return 0, ErrInvalidRomanNumeral
	}

	rest, err := sumRomanDigits(s[1:])
	if err != nil {
		return 0, err
	}

	if len(s) > 1 && current < romanDigits[s[1]] {
		return rest - current, nil
	}

	return rest + current, nil
}
