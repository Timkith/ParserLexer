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

		if raw[pos] == ';' && pos < len(raw) {
			pos++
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

func StringHandler(data []byte, pos int) (StringValue, int, error) { //ключ|тип:длина:знач;
	pos++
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
	pos++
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
			str_value := string(data[pos:i])
			int_value, err := strconv.Atoi(str_value)
			if err != nil {
				return IntValue{}, 0, err
			}
			var result IntValue
			result.value = int64(int_value)
			pos = i
			return result, pos, nil
		}
	}
	return IntValue{}, 0, fmt.Errorf("invalid format")
}
