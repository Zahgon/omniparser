package transform

import (
	"reflect"

	"github.com/jf-tech/omniparser/idr"
)

func (p *parseCtx) invokeCustomFunc(n *idr.Node, customFuncDecl *CustomFuncDecl) (interface{}, error) {
	_ = "STUB: not implemented"
	// In validation, we've validated the custom func exists.
	return nil, nil
}

// result[0] - result from custom function
// result[1] - error from custom function

func (p *parseCtx) prepArgValues(
	n *idr.Node, customFuncDecl *CustomFuncDecl, fnType reflect.Type) ([]reflect.Value, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// All custom_func's has 0-th arg as *transformctx.Ctx

// Some newer custom_func's can have *idr.Node as secondary default arg.

// Now process all normal args to the custom_func.

func getFuncArgType(fnType reflect.Type, argIndex int) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}
