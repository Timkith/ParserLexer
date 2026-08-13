package parser

import (
	"fmt"
	"strconv"
)

func Trim(raw []byte, pos int) int {
	for pos < len(raw) && (raw[pos] == '\n' ||
		raw[pos] == '\r' || raw[pos] == '\t' || raw[pos] == ' ') { // regexp
		pos++
	}
	return pos
}

func ParseSession(raw []byte) ([]SessionEntry, error) {
	pos := Trim(raw, 0)
	var entries []SessionEntry
	for pos < len(raw) {
		pos = Trim(raw, pos)
		if pos == len(raw) {
			break
		}
		sess, newPos, err := ParseEntry(raw, pos)
		if err != nil {
			return nil, err
		}
		pos = newPos

		entries = append(entries, sess)

		if pos < len(raw) && raw[pos] == ';' {
			pos++
			pos = Trim(raw, pos)
		}
	}

	return entries, nil
}

func ParseEntry(data []byte, pos int) (SessionEntry, int, error) {
	var pair SessionEntry
	for i := pos; i < len(data); i++ {
		if data[i] == '|' {
			pair.Key = string(data[pos:i])
			pos = i + 1
			var err error
			pair.Value, pos, err = ParseValue(data, pos)
			if err != nil {
				return SessionEntry{}, pos, err
			}
			return pair, pos, nil
		}
	}
	return pair, pos, fmt.Errorf("invalid format |")
}

func ParseValue(data []byte, pos int) (SessionValue, int, error) {
	var pair SessionValue
	switch data[pos] {
	case 's':
		return StringHandler(data, pos)
	case 'i':
		return IntHandler(data, pos)
	case 'd':
		return FloatHandler(data, pos)
	case 'b':
		return BoolHandler(data, pos)
	case 'N':
		return NullHandler(data, pos)
	case 'a':
		return ArrayHandler(data, pos)
		//case 'O':
		//	return ObjectHandler(data, pos)
	}
	return pair, pos, fmt.Errorf("invalid session value")
}

func FindLen(data []byte, pos int) (int, int, error) {
	for i := pos; i < len(data); i++ {
		if data[i] == ':' {
			length, err := strconv.Atoi(string(data[pos:i]))
			return length, i + 1, err
		}
	}
	return 0, pos, fmt.Errorf("invalid len")
}

func StringHandler(data []byte, pos int) (StringValue, int, error) {

	pos++ // skip 's'
	if pos >= len(data) || data[pos] != ':' {
		return StringValue{}, 0, fmt.Errorf("invalid format")
	}
	pos++

	length, pos, err := FindLen(data, pos)
	if err != nil {
		return StringValue{}, 0, err
	}

	if data[pos] != '"' {
		return StringValue{}, 0, fmt.Errorf("invalid format with first \"")
	}
	pos++

	var str StringValue
	str.value = string(data[pos : pos+length])
	pos += length

	if data[pos] != '"' {
		return StringValue{}, 0, fmt.Errorf("invalid format with second\"")
	}
	pos++
	if data[pos] != ';' {
		return StringValue{}, 0, fmt.Errorf("invalid format with ; ")
	}

	return str, pos, nil
}

func IntHandler(data []byte, pos int) (IntValue, int, error) { // i:123123;
	pos++
	if pos >= len(data) || data[pos] != ':' {
		return IntValue{}, 0, fmt.Errorf("invalid format with :")
	}
	pos++
	for i := pos; i < len(data); i++ {
		if data[i] == ';' {
			strValue := string(data[pos:i])
			intValue, err := strconv.Atoi(strValue)
			if err != nil {
				return IntValue{}, 0, err
			}
			var result IntValue
			result.value = int64(intValue)
			pos = i
			if data[pos] != ';' {
				return IntValue{}, 0, fmt.Errorf("invalid format with ;")
			}
			return result, pos, nil
		}
	}
	return IntValue{}, 0, fmt.Errorf("invalid format")
}

func FloatHandler(data []byte, pos int) (FloatValue, int, error) {
	pos++
	if pos >= len(data) || data[pos] != ':' {
		return FloatValue{}, 0, fmt.Errorf("invalid format with : ")
	}
	pos++
	for i := pos; i < len(data); i++ {
		if data[i] == ';' {
			strValue := string(data[pos:i])
			floatValue, err := strconv.ParseFloat(strValue, 64)
			if err != nil {
				return FloatValue{}, 0, err
			}
			var result FloatValue
			result.value = floatValue
			pos = i
			return result, pos, nil
		}
	}
	return FloatValue{}, 0, fmt.Errorf("invalid format")
}

func BoolHandler(data []byte, pos int) (BoolValue, int, error) {
	pos++
	if pos >= len(data) || data[pos] != ':' {
		return BoolValue{}, 0, fmt.Errorf("invalid format with : ")
	}
	pos++
	for i := pos; i < len(data); i++ {
		if data[i] == ';' {
			boolValue := string(data[pos:i])
			var result BoolValue
			pos = i
			if boolValue == "1" {
				result.value = true
			} else if boolValue == "0" {
				result.value = false
			} else {
				return BoolValue{}, 0, fmt.Errorf("invalid format with value")
			}
			return result, pos, nil
		}
	}
	return BoolValue{}, 0, fmt.Errorf("invalid format")
}

func NullHandler(data []byte, pos int) (NullValue, int, error) {
	if pos >= len(data) || data[pos] != 'N' {
		return NullValue{}, 0, fmt.Errorf("expected N")
	}
	pos++
	if data[pos] != ';' {
		return NullValue{}, 0, fmt.Errorf("invalid format")
	}
	return NullValue{}, pos, nil
}

func ArrayHandler(data []byte, pos int) (ArrayValue, int, error) {
	pos++
	if pos >= len(data) || data[pos] != ':' {
		return ArrayValue{}, 0, fmt.Errorf("invalid format")
	}
	pos++

	length, pos, err := FindLen(data, pos)
	if err != nil {
		return ArrayValue{}, 0, err
	}

	if pos >= len(data) || data[pos] != '{' {
		return ArrayValue{}, 0, fmt.Errorf("invalid format with {")
	}
	pos++

	isKey := true
	var currentPair SessionEntry
	var result ArrayValue

	for i := 0; i < length*2 && pos < len(data); i++ {
		pos = Trim(data, pos)
		if pos >= len(data) {
			break
		}

		current, newPos, err := ParseValue(data, pos)
		if err != nil {
			return ArrayValue{}, 0, err
		}

		pos = newPos

		if pos < len(data) && data[pos] == ';' {
			pos++
		} else if pos < len(data) && data[pos] == '}' {
			pos++
			if pos < len(data) && data[pos] == ';' {
				pos++
			}
		}

		if isKey {
			currentPair.Key = fmt.Sprint(GetValueFromSV(current))
			isKey = false
		} else {
			currentPair.Value = current
			result.value = append(result.value, currentPair)
			currentPair = SessionEntry{}
			isKey = true
		}
	}

	pos = Trim(data, pos)
	if pos >= len(data) {
		return ArrayValue{}, 0, fmt.Errorf("unexpected end of data")
	}

	if data[pos] != '}' {
		return ArrayValue{}, 0, fmt.Errorf("invalid format }, got '%c' at pos %d", data[pos], pos)
	}

	return result, pos, nil
}
