package strconvutils

import (
	"fmt"
	"reflect"
	"strconv"
)

func ParseNumber[T Number](s string) (T, error) {
	var zero T

	typeof := reflect.TypeOf(zero)

	switch kind := typeof.Kind(); {
	case kind >= reflect.Int && kind <= reflect.Int64:
		v, err := strconv.ParseInt(s, 10, typeof.Bits())
		return T(v), err

	case kind >= reflect.Uint && kind <= reflect.Uint64:
		v, err := strconv.ParseUint(s, 10, typeof.Bits())
		return T(v), err

	case kind == reflect.Float32 || kind == reflect.Float64:
		v, err := strconv.ParseFloat(s, typeof.Bits())
		return T(v), err

	default:
		return zero, fmt.Errorf("unsupported numeric type %T", zero)
	}
}

func ParseInt[T Int](s string) (T, error) {
	var zero T

	v, err := strconv.ParseInt(s, 10, reflect.TypeOf(zero).Bits())
	return T(v), err
}

func ParseUint[T UInt](s string) (T, error) {
	var zero T

	v, err := strconv.ParseUint(s, 10, reflect.TypeOf(zero).Bits())
	return T(v), err
}

func ParseFloat[T Float](s string) (T, error) {
	var zero T

	v, err := strconv.ParseFloat(s, reflect.TypeOf(zero).Bits())
	return T(v), err
}
