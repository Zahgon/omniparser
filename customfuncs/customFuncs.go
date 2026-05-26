package customfuncs

import (
	"github.com/jf-tech/omniparser/transformctx"
)

// CustomFuncType is the type of custom function. Has to use interface{} given we support
// non-variadic and variadic functions.
type CustomFuncType = interface{}

// CustomFuncs is a map from custom func names to an actual custom func.
type CustomFuncs = map[string]CustomFuncType

// Merge merges multiple custom func maps into one.
func Merge(funcs ...CustomFuncs) CustomFuncs { _ = "STUB: not implemented"; return *new(CustomFuncs) }

// CommonCustomFuncs contains the most basic and frequently-used custom functions that are suitable
// for all versions of schemas.
var CommonCustomFuncs = map[string]CustomFuncType{
	// keep these custom funcs lexically sorted
	"coalesce":                Coalesce,
	"concat":                  Concat,
	"dateTimeLayoutToRFC3339": DateTimeLayoutToRFC3339,
	"dateTimeToEpoch":         DateTimeToEpoch,
	"dateTimeToRFC3339":       DateTimeToRFC3339,
	"epochToDateTimeRFC3339":  EpochToDateTimeRFC3339,
	"lower":                   Lower,
	"now":                     Now,
	"upper":                   Upper,
	"uuidv3":                  UUIDv3,
}

// Coalesce returns the first non-empty string of the input strings. If no input strings are given or
// all of them are empty, then an empty string is returned. Note: a blank string (with only whitespaces)
// is not considered as empty.
func Coalesce(_ *transformctx.Ctx, strs ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Concat concatenates a number of strings together. If no strings specified, "" is returned.
func Concat(_ *transformctx.Ctx, strs ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Lower lowers the case of an input string.
func Lower(_ *transformctx.Ctx, s string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Upper uppers the case of an input string.
func Upper(_ *transformctx.Ctx, s string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// UUIDv3 uses MD5 to produce a consistent/stable UUID for an input string.
func UUIDv3(_ *transformctx.Ctx, s string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
