package parser

type SessionValue interface {
	isSessionValue()
}

type SessionEntry struct {
	Key   string
	Value SessionValue
}

//func NewSessionEntry(key string, value SessionValue) SessionEntry {
//	return SessionEntry{key, value}
//}

func CompareSE(FirstSE, SecondSE SessionEntry) bool {
	return FirstSE.Key != SecondSE.Key || FirstSE.Value != SecondSE.Value
}

func CompareSESlices(FirstSESlice []SessionEntry, SecondSESlice []SessionEntry) bool {
	if len(FirstSESlice) != len(SecondSESlice) {
		return false
	}
	for i := 0; i < len(FirstSESlice); i++ {
		if !CompareSE(FirstSESlice[i], SecondSESlice[i]) {
			return false
		}
	}
	return true
}

type StringValue struct{ value string }

func (StringValue) isSessionValue() {}

func NewStringValue(value string) StringValue {
	return StringValue{value: value}
}

func GetStringValue(value StringValue) string {
	return value.value
}

type IntValue struct{ value int64 }

func (IntValue) isSessionValue() {}

func NewIntValue(value int64) IntValue {
	return IntValue{value: value}
}

func GetIntValue(value IntValue) int64 {
	return value.value
}

type BoolValue struct{ value bool }

func (BoolValue) isSessionValue() {}

func NewBoolValue(value bool) BoolValue {
	return BoolValue{value: value}
}

func GetBoolValue(value BoolValue) bool {
	return value.value
}

type FloatValue struct{ value float64 }

func (FloatValue) isSessionValue() {}

func NewFloatValue(value float64) FloatValue {
	return FloatValue{value: value}
}

func GetFloatValue(value FloatValue) float64 {
	return value.value
}

type NullValue struct{}

func (NullValue) isSessionValue() {}

func NewNullValue() NullValue {
	return NullValue{}
}

type ArrayValue struct{ value []SessionEntry }

func (ArrayValue) isSessionValue() {}

func NewArrayValue(value []SessionEntry) ArrayValue {
	return ArrayValue{value: value}
}

func GetArrayValue(value ArrayValue) []SessionEntry {
	return value.value
}

//понимание ключ+значение в формате php что как и зачем
//я разобрался с форматом написания корректного теста, но надо понять саму логику хранения php
