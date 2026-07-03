package bencode

import (
	"fmt"
	"strconv"
	"unicode"
)

// Example:
// - 5:hello -> hello
// - 10:hello12345 -> hello12345
// - i52e -> 52
// - i-52e -> -52
// - l5:helloi52ee -> ["hello", 52]
// - d3:foo3:bar5:helloi52ee -> {"hello": 52, "foo":"bar"}
func ParseSingleValue(input string, pointer int) (interface{}, int, error) {
	firstByte := rune(input[pointer])

	switch {
	// string
	case unicode.IsDigit(firstByte):

		var firstColonIndex int

		for i := pointer; i < len(input); i++ {
			if input[i] == ':' {
				firstColonIndex = i
				break
			}
		}

		lengthStr := input[pointer:firstColonIndex]

		length, err := strconv.Atoi(lengthStr)
		if err != nil {
			return "", 0, err
		}

		strStart := firstColonIndex + 1
		strEnd := strStart + length
		return input[strStart:strEnd], strEnd, nil
	// integer
	case firstByte == 'i':
		isNegative := rune(input[1]) == '-'
		var firstDigitIndex int
		if isNegative {
			pointer++
			firstDigitIndex = pointer + 1
		} else {
			firstDigitIndex = pointer + 1
		}

		digits := []byte{}
		for i := firstDigitIndex; i < len(input); i++ {
			pointer++
			if rune(input[i]) == 'e' {
				pointer++
				break
			} else if unicode.IsDigit(rune(input[i])) {
				digits = append(digits, input[i])
			} else {
				return nil, 0, fmt.Errorf("expected to have digit or 'e' but got: %c", input[i])
			}
		}

		res, err := strconv.Atoi(string(digits))
		if err != nil {
			return nil, 0, err
		}

		if isNegative {
			return -res, pointer, nil
		} else {
			return res, pointer, nil
		}
	// array
	case firstByte == 'l':
		res := []interface{}{}
		pointer++
		for {
			if input[pointer] == 'e' {
				pointer++
				break
			}
			val, p, err := ParseSingleValue(input, pointer)
			if err != nil {
				return nil, 0, err
			}
			res = append(res, val)
			pointer = p
		}
		return res, pointer, nil
	// dict
	case firstByte == 'd':
		res := map[string]interface{}{}
		pointer++
		for {
			if input[pointer] == 'e' {
				pointer++
				break
			}
			key, p, err := ParseSingleValue(input, pointer)
			if err != nil {
				return nil, 0, err
			}
			if _, ok := key.(string); !ok {
				return nil, 0, fmt.Errorf("expected dict key to be string, but was %T", key)
			}

			val, p, err := ParseSingleValue(input, p)
			if err != nil {
				return nil, 0, err
			}
			res[key.(string)] = val
			pointer = p
		}
		return res, pointer, nil
	default:
		return "", 0, fmt.Errorf("Only strings, integers, lists and dicts are supported at the moment")
	}
}
