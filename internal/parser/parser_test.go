package parser

import (
	"fmt"
	"testing"
)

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
