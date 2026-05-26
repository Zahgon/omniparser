package transform

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
)

// Note: isEmpty panics if v is nil.
func isEmpty(v interface{}) bool { _ = "STUB: not implemented"; return false }

type convFunc func(v interface{}) (interface{}, error)

var convStrToInt convFunc = func(v interface{}) (interface{}, error) { return strconv.ParseInt(v.(string), 10, 64) }
var convStrToFloat convFunc = func(v interface{}) (interface{}, error) { return strconv.ParseFloat(v.(string), 64) }
var convStrToBool convFunc = func(v interface{}) (interface{}, error) { return strconv.ParseBool(v.(string)) }
var convIntToFloat convFunc = func(v interface{}) (interface{}, error) { return float64(reflect.ValueOf(v).Int()), nil }
var convUintToFloat convFunc = func(v interface{}) (interface{}, error) { return float64(reflect.ValueOf(v).Uint()), nil }
var convFloatToInt convFunc = func(v interface{}) (interface{}, error) { return int64(reflect.ValueOf(v).Float()), nil }
var convToStr convFunc = func(v interface{}) (interface{}, error) { return fmt.Sprintf("%v", v), nil }

var errTypeConversionNotSupported = errors.New("type conversion not supported")

func resultTypeConversion(v interface{}, resultType resultType) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func normalizeAndSaveValue(decl *Decl, v interface{}, save func(interface{})) error {
	_ = "STUB: not implemented"
	return nil
}

func normalizeAndReturnValue(decl *Decl, v interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
