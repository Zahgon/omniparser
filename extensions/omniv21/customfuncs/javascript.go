package customfuncs

import (
	"sync"

	"github.com/dop251/goja"
	"github.com/jf-tech/go-corelib/caches"

	"github.com/jf-tech/omniparser/idr"
	"github.com/jf-tech/omniparser/transformctx"
)

const (
	argNameNode = "_node"
)

// JSProgramCache caches *goja.Program. A *goja.Program is compiled javascript, and it can be used
// across multiple goroutines and across different *goja.Runtime. If default loading cache capacity
// is not desirable, change JSProgramCache to a loading cache with a different capacity at package
// init time. Be mindful this will be shared across all use cases inside your process.
var JSProgramCache *caches.LoadingCache

// jsRuntimePool caches *goja.Runtime whose creation is expensive such that we want to have a pool
// of them to amortize the initialization cost. However, a *goja.Runtime cannot be used by two/more
// javascript's at the same time, thus the use of sync.Pool. Not user customizable.
var jsRuntimePool sync.Pool

// NodeToJSONCache caches *idr.Node to JSON translations.
var NodeToJSONCache *caches.LoadingCache

// For debugging/testing purpose, so we can easily disable all the caches. But not exported. We always
// want caching in production.
var disableCaching = false

func resetCaches() { _ = "STUB: not implemented"; return }

func init() {
	resetCaches()
}

func getProgram(js string) (*goja.Program, error) { _ = "STUB: not implemented"; return nil, nil }

func getNodeJSON(n *idr.Node) string { _ = "STUB: not implemented"; return "" }

func execProgram(program *goja.Program, args map[string]interface{}) (goja.Value, error) {
	_ = "STUB: not implemented"
	return *new(goja.Value), nil
}

// wipe out all the args in prep for next exec.

// JavaScriptWithContext is a custom_func that runs a javascript with optional arguments and
// with contextual '_node' JSON, if idr.Node is provided.
func JavaScriptWithContext(_ *transformctx.Ctx, n *idr.Node, js string, args ...interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// JavaScript is a custom_func that runs a javascript with optional arguments and without contextual
// '_node' JSON provided.
func JavaScript(ctx *transformctx.Ctx, js string, args ...interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
