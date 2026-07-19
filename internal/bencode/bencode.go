package bencode

import (
	"fmt"
	"sort"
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
func Unmarshall(input string, pointer int) (interface{}, int, error) {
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
			val, p, err := Unmarshall(input, pointer)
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
			key, p, err := Unmarshall(input, pointer)
			if err != nil {
				return nil, 0, err
			}
			if _, ok := key.(string); !ok {
				return nil, 0, fmt.Errorf("expected dict key to be string, but was %T", key)
			}

			val, p, err := Unmarshall(input, p)
			if err != nil {
				return nil, 0, err
			}
			res[key.(string)] = val
			pointer = p
		}
		return res, pointer, nil
	default:
		return "", 0, fmt.Errorf(
			"Only strings, integers, lists and dicts are supported at the moment",
		)
	}
}

func Marshall(value interface{}) (string, error) {
	switch it := value.(type) {
	case string:
		return fmt.Sprintf("%d:%s", len(it), it), nil
	case int:
		return fmt.Sprintf("i%de", value), nil
	case byte: // uint8
		return fmt.Sprintf("i%de", it), nil
	case uint32:
		return fmt.Sprintf("i%de", it), nil
	case []interface{}:
		res := "l"
		for _, v := range it {
			val, err := Marshall(v)
			if err != nil {
				return "", err
			}
			res += val
		}
		res += "e"
		return res, nil
	case map[string]byte:
		converted := make(map[string]interface{}, len(it))
		for k, v := range it {
			converted[k] = v
		}
		return Marshall(converted) // recurse into the existing map logic
	case map[string]interface{}:
		keys := make([]string, 0, len(it))
		for k := range it {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		res := "d"
		for _, k := range keys {
			key, err := Marshall(k)
			if err != nil {
				return "", err
			}
			res += key
			val, err := Marshall(it[k])
			if err != nil {
				return "", err
			}
			res += val
		}
		res += "e"
		return res, nil
	default:
		return "", fmt.Errorf(
			"Only strings, integers, lists and dicts are supported at the moment",
		)
	}
}
