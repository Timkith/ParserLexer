package parser

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseSession(t *testing.T) {
	tests := []struct {
		name     string
		raw      []byte
		expected []SessionEntry
		wantErr  bool
	}{
		{
			name: "Базовый случай",
			raw:  []byte("counter|i:1;id|i:105;"),
			expected: []SessionEntry{
				NewSessionEntry("counter", NewIntValue(1)),
				NewSessionEntry("id", NewIntValue(105)),
			},
			wantErr: false,
		},
		{
			name:     "Пустая строка",
			raw:      []byte(""),
			expected: nil,
			wantErr:  false,
		},
		{
			name:     "Строка только из пробелов",
			raw:      []byte("   \n\t  "),
			expected: nil,
			wantErr:  false,
		},
		{
			name: "Пробелы между записями и в начале или в конце",
			raw:  []byte("  counter|i:1;   id|i:105;  "),
			expected: []SessionEntry{
				NewSessionEntry("counter", NewIntValue(1)),
				NewSessionEntry("id", NewIntValue(105)),
			},
			wantErr: false,
		},
		{
			name:     "Отсутствие точки с запятой в самом конце",
			raw:      []byte("counter|i:1;id|i:105"),
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "Ошибка парсинга некорректной записи",
			raw:      []byte("counter|i:1;broken_entry_without_value;id|i:105"),
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSession(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSession() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ParseSession() got = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestParseEntry(t *testing.T) {
	tests := []struct {
		raw      []byte
		pos      int
		expected SessionEntry
	}{
		{[]byte("counter|i:1;"), 0, NewSessionEntry("counter", NewIntValue(1))},
		{[]byte("id|i:105;"), 0, NewSessionEntry("id", NewIntValue(105))},
		{[]byte("name|s:5:\"Alice\";"), 0, NewSessionEntry("name", NewStringValue("Alice"))},
		{[]byte("active|b:1;"), 0, NewSessionEntry("active", NewBoolValue(true))},
		{[]byte("deleted_at|N;"), 0, NewSessionEntry("deleted_at", NewNullValue())},
		//{
		//	[]byte("user|a:2:{s:2:\"id\";i:42;s:4:\"role\";s:5:\"admin\";}"),
		//	0,
		//	NewSessionEntry("user", NewArrayValue([]SessionEntry{NewSessionEntry("id", NewIntValue(42)), сначала проверить ArrayHandler
		//		NewSessionEntry("role", NewStringValue("admin"))})),
		//},
		{
			[]byte("pipe_test|s:15:\"value|with|pipe\";"),
			0,
			NewSessionEntry("pipe_test", NewStringValue("value|with|pipe")),
		},
	}
	for _, test := range tests {
		t.Run("ParseEntry", func(t *testing.T) {
			resValue, resPos, err := ParseEntry(test.raw, test.pos)
			if err != nil {
				t.Errorf("ParseValue(%q, %d): %v", test.raw, test.pos, err)
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("%d != %d", resPos, len(test.raw)-1)
			}

			if resValue != test.expected {
				t.Errorf("%d != %d", resValue.Value, test.expected.Value)
			}
		})
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		raw      []byte
		pos      int
		expected SessionValue
	}{
		{[]byte("s:3:\"cat\";"), 0, NewStringValue("cat")},
		{[]byte("i:-321;"), 0, NewIntValue(-321)},
		{[]byte("d:12.3123;"), 0, NewFloatValue(12.3123)},
		{[]byte("b:1;"), 0, NewBoolValue(true)},
		//{[]byte("N;")}, 0, NewNullValue()}, не пон, какая-то бурда
		//{[]byte(`a:2:{i:1;s:30:"PHP code tester Sandbox Online";}`), 0, NewArrayValue([]SessionEntry{
		//	NewSessionEntry("1", NewStringValue("PHP code tester Sandbox Online")),
		//})}, пока не затэщу остальные, не раскоммичу
	}
	for _, test := range tests {
		t.Run("ParseValue", func(t *testing.T) {
			resValue, resPos, err := ParseValue(test.raw, test.pos)
			if err != nil {
				t.Errorf("ParseValue(%q, %d): %v", test.raw, test.pos, err)
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("%d != %d", resPos, len(test.raw)-1)
			}

			if resValue != test.expected {
				t.Errorf("%d != %d", resValue, test.expected)
			}
		})
	}
}

func TestFindLen(t *testing.T) {
	tests := []struct {
		raw      []byte
		pos      int
		expected int
	}{
		{[]byte("123:"), 0, 123},
		{[]byte("\n321:"), 1, 321},
		{[]byte("\n\t\r0:"), 3, 0},
	}
	for _, test := range tests {
		t.Run("FindLen", func(t *testing.T) {
			t.Parallel()
			length, pos, err := FindLen(test.raw, test.pos)
			if err != nil {
				t.Errorf("FindLen fail 1")
			}
			if length != test.expected {
				t.Errorf("FindLen fail 2")
			}
			if pos != len(test.raw) {
				t.Errorf("FindLen fail 3")
			}
		})
	}
}

func TestStringHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected string
	}{
		{[]byte("s:3:\"cat\";"), 0, "cat"},
		{[]byte("s:1:\"c\";"), 0, "c"},
		{[]byte("s:10:\"catttttttt\";"), 0, "catttttttt"},
		{[]byte("s:0:\"\";"), 0, ""},
	}
	for _, test := range tests {
		t.Run("StringHandler", func(t *testing.T) {
			resValue, resPos, err := StringHandler(test.raw, test.position)
			if err != nil {
				t.Errorf("StringHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("StringHandler fail 2")
			}
			if resValue.value != test.expected {
				fmt.Println(resValue.value)
			}
		})
	}
}

func TestIntHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected int64
	}{
		{[]byte("i:123123;"), 0, 123123},
		{[]byte("i:-321;"), 0, -321},
		{[]byte("i:0;"), 0, 0},
	}
	for _, test := range tests {
		t.Run("IntHandler", func(t *testing.T) {
			resValue, resPos, err := IntHandler(test.raw, test.position)
			if err != nil {
				t.Errorf("IntHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("IntHandler fail 2")
			}
			if resValue.value != test.expected {
				t.Errorf("IntHandler fail 3")
			}
		})
	}
}

func TestFloatHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected float64
	}{
		{[]byte("d:12.3123;"), 0, 12.3123},
		{[]byte("d:-3.21;"), 0, -3.21},
		{[]byte("d:0.0;"), 0, 0.0},
	}
	for _, test := range tests {
		t.Run("IntHandler", func(t *testing.T) {
			resValue, resPos, err := FloatHandler(test.raw, test.position)
			if err != nil {
				t.Errorf("FloatHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("FloatHandler fail 2")
			}
			if resValue.value != test.expected {
				t.Errorf("FloatHandler fail 3")
			}
		})
	}
}

func TestBoolHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected bool
	}{
		{[]byte("b:1;"), 0, true},
		{[]byte("b:0;"), 0, false},
	}
	for _, test := range tests {
		t.Run("IntHandler", func(t *testing.T) {
			resValue, resPos, err := BoolHandler(test.raw, test.position)
			if err != nil {
				t.Errorf("FloatHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				fmt.Println(resPos)
				t.Errorf("FloatHandler fail 2")
			}
			if resValue.value != test.expected {
				t.Errorf("FloatHandler fail 3")
			}
		})
	}
}

func TestArrayHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected []SessionEntry
	}{
		{
			raw:      []byte(`a:1:{i:1;s:30:"PHP code tester Sandbox Online";}`),
			position: 0,
			expected: []SessionEntry{
				{Key: "1", Value: NewStringValue("PHP code tester Sandbox Online")},
			},
		},
		{
			raw:      []byte(`a:0:{}`),
			position: 0,
			expected: []SessionEntry{},
		},
		{
			raw:      []byte(`a:1:{i:0;a:1:{s:3:"foo";N;}}`),
			position: 0,
			expected: []SessionEntry{
				{
					Key: "0",
					Value: NewArrayValue([]SessionEntry{
						{Key: "foo", Value: NewNullValue()},
					}),
				},
			},
		},
	}
	for _, test := range tests {
		t.Run("ArrayHandler", func(t *testing.T) {
			resValue, resPos, err := ArrayHandler(test.raw, test.position)
			if err != nil {
				fmt.Println(err)
				t.Errorf("ArrayHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				t.Errorf("ArrayHandler fail 2")
			}
			if !CompareSESlices(resValue.value, test.expected) {
				t.Errorf("ArrayHandler fail 3")
			}
		})
	}
}
