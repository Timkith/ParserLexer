package parser

import (
	"fmt"
	"testing"
)

func TestParseValue(t *testing.T) {
	tests := []struct {
		raw      []byte
		pos      int
		expected SessionValue
	}{
		{[]byte("s"), 0, SessionValue},
		{[]byte()},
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

//func TestMakeVectorSE(t *testing.T) {
//	arr := []SessionValue{NewBoolValue(true), NewStringValue("cat"), NewIntValue(0), NewFloatValue(0),
//		NewFloatValue(1.23), NewNullValue()}
//	if GetBoolValue(BoolValue(arr[0])) != true {
//		t.Errorf("GetBoolValue fail")
//	}
//}

func TestArrayHandler(t *testing.T) {
	tests := []struct {
		raw      []byte
		position int
		expected []SessionEntry
	}{
		{
			raw:      []byte(`a:2:{i:1;s:30:"PHP code tester Sandbox Online";}`),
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
				t.Errorf("ArrayHandler fail 1")
			}
			if resPos != len(test.raw)-1 {
				fmt.Println(resPos)
				t.Errorf("ArrayHandler fail 2")
			}
			if !CompareSESlices(resValue.value, test.expected) {
				t.Errorf("ArrayHandler fail 3")
			}
		})
	}
}
