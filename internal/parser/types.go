package parser

type SessionValue interface {
	isSessionValue()
}

func GetValueFromSV(sv SessionValue) any {
	if sv == nil {
		return nil
	}
	switch v := sv.(type) {
	case StringValue:
		return v.value
	case IntValue:
		return v.value
	case BoolValue:
		return v.value
	case FloatValue:
		return v.value
	case NullValue:
		return nil
	case ArrayValue:
		return v.value
	default:
		return nil
	}
}

type SessionEntry struct {
	Key   string
	Value SessionValue
}

func NewSessionEntry(key string, value SessionValue) SessionEntry {
	return SessionEntry{key, value}
}

func CompareSE(FirstSE, SecondSE SessionEntry) bool {
	if FirstSE.Key != SecondSE.Key {
		return false
	}
	return CompareSV(FirstSE.Value, SecondSE.Value)
}
func CompareSV(a, b SessionValue) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case StringValue:
		if bv, ok := b.(StringValue); ok {
			return av.value == bv.value
		}
	case IntValue:
		if bv, ok := b.(IntValue); ok {
			return av.value == bv.value
		}
	case BoolValue:
		if bv, ok := b.(BoolValue); ok {
			return av.value == bv.value
		}
	case FloatValue:
		if bv, ok := b.(FloatValue); ok {
			return av.value == bv.value
		}
	case NullValue:
		_, ok := b.(NullValue)
		return ok
	case ArrayValue:
		if bv, ok := b.(ArrayValue); ok {
			return CompareSESlices(av.value, bv.value)
		}
	}
	return false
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

type IntValue struct{ value int64 }

func (IntValue) isSessionValue() {}

func NewIntValue(value int64) IntValue {
	return IntValue{value: value}
}

type BoolValue struct{ value bool }

func (BoolValue) isSessionValue() {}

func NewBoolValue(value bool) BoolValue {
	return BoolValue{value: value}
}

type FloatValue struct{ value float64 }

func (FloatValue) isSessionValue() {}

func NewFloatValue(value float64) FloatValue {
	return FloatValue{value: value}
}

type NULL struct{}

func NewNULL() NULL { return NULL{} }

type NullValue struct{ value NULL }

func (NullValue) isSessionValue() {}

func NewNullValue() NullValue {
	return NullValue{}
}

type ArrayValue struct{ value []SessionEntry }

func (ArrayValue) isSessionValue() {}

func NewArrayValue(value []SessionEntry) ArrayValue {
	return ArrayValue{value: value}
}
