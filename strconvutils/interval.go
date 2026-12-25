package strconvutils

import (
	"fmt"
	"math"
	"strings"

	"github.com/nguiland/go-libs-commons/stringutils"
)

type intervalKind string

const (
	closed    intervalKind = "closed"
	open      intervalKind = "open"
	leftOpen  intervalKind = "leftOpen"
	rightOpen intervalKind = "rightOpen"
)

func ParseNumberInClosedInterval[T Number](value string, lower, upper T) (T, error) {
	return parseNumberInInterval(value, lower, upper, closed)
}

func ParseNumberInOpenInterval[T Number](value string, lower, upper T) (T, error) {
	return parseNumberInInterval(value, lower, upper, open)
}

func ParseNumberInLeftOpenInterval[T Number](value string, lower, upper T) (T, error) {
	return parseNumberInInterval(value, lower, upper, leftOpen)
}

func ParseNumberInRightOpenInterval[T Number](value string, lower, upper T) (T, error) {
	return parseNumberInInterval(value, lower, upper, rightOpen)
}

func parseNumberInInterval[T Number](value string, lower, upper T, kind intervalKind) (T, error) {
	var zero T

	if !intervalKindIsValid(kind) {
		return zero, fmt.Errorf("unsupported interval kind %q", kind)
	}

	if math.IsNaN(float64(lower)) || math.IsNaN(float64(upper)) {
		return zero, fmt.Errorf("interval boundaries cannot be NaN")
	}

	if lower > upper {
		return zero, fmt.Errorf("lower cannot be greater than upper")
	}

	value = strings.TrimSpace(value)

	if value == stringutils.Empty {
		return zero, fmt.Errorf("value cannot be empty")
	}

	number, err := ParseNumber[T](value)
	if err != nil {
		return zero, fmt.Errorf("%q is not a valid number: %w", value, err)
	}

	if math.IsNaN(float64(number)) {
		return zero, fmt.Errorf("%q cannot be NaN", value)
	}

	if !numberInInterval(number, lower, upper, kind) {
		return zero, fmt.Errorf("%v is not in %s", number, intervalBoundsLabel(lower, upper, kind))
	}

	return number, nil
}

func intervalKindIsValid(kind intervalKind) bool {
	switch kind {
	case closed, open, leftOpen, rightOpen:
		return true
	default:
		return false
	}
}

func numberInInterval[T Number](value, lower, upper T, kind intervalKind) bool {
	switch kind {
	case closed:
		return lower <= value && value <= upper
	case open:
		return lower < value && value < upper
	case leftOpen:
		return lower < value && value <= upper
	case rightOpen:
		return lower <= value && value < upper
	default:
		return false
	}
}

func intervalBoundsLabel[T Number](lower, upper T, kind intervalKind) string {
	left, right := "(", ")"

	switch kind {
	case closed:
		left = "["
		right = "]"
	case rightOpen:
		left = "["
	case leftOpen:
		right = "]"
	}

	return fmt.Sprintf("%s%v, %v%s", left, lower, upper, right)
}
