package transform

import (
	"github.com/jf-tech/omniparser/customfuncs"
	"github.com/jf-tech/omniparser/idr"
	"github.com/jf-tech/omniparser/transformctx"
)

type parseCtx struct {
	transformCtx          *transformctx.Ctx
	customFuncs           customfuncs.CustomFuncs
	customParseFuncs      CustomParseFuncs // Deprecated.
	disableTransformCache bool             // by default, we have caching on. only in some tests we turn caching off.
	transformCache        map[string]interface{}
}

// NewParseCtx creates new context for parsing and transforming a *Node (and its sub-tree) into an output record.
func NewParseCtx(
	transformCtx *transformctx.Ctx,
	customFuncs customfuncs.CustomFuncs,
	customParseFuncs CustomParseFuncs) *parseCtx {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseCtx) ParseNode(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseConst(decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseExternal(decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func xpathQueryNeeded(decl *Decl) bool {
	_ = "STUB: not implemented"
	// For a given transform, we only do xpath query, if
	// - it has "xpath" or "xpath_dynamic" defined in its decl AND
	// - it is not a child of array decl.
	// The second condition is because for array's child transform, the xpath query is done at array level.
	// See details in parseArray().
	// Now, if the transform is FINAL_OUTPUT, we never do xpath query on that, FINAL_OUTPUT's content node
	// is always supplied by reader.
	return false
}

func (p *parseCtx) computeXPath(n *idr.Node, decl *Decl) (xpath string, dynamic bool, err error) {
	_ = "STUB: not implemented"
	return "", false, nil
}

func (p *parseCtx) computeXPathDynamic(n *idr.Node, xpathDynamicDecl *Decl) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func xpathMatchFlags(dynamic bool) uint { _ = "STUB: not implemented"; return 0 }

func (p *parseCtx) querySingleNodeFromXPath(n *idr.Node, decl *Decl) (*idr.Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseField(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseCustomFunc(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseCustomParse(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseCtx) parseObject(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// value returned by p.ParseNode is already normalized, thus this
// normalizeAndSaveValue won't fail.

func (p *parseCtx) parseArray(n *idr.Node, decl *Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if a particular child Decl has xpath, then we'll multi-select nodes based on that
// xpath, transform each of the nodes based on the child Decl, and save to the array.
// if a particular child Decl has no xpath, then we'll simply use its parent n, i.e.
// the current n, and do child Decl transform and save to the array.
// Note computeXPath() already does this for us: if xpath/xpath_dynamic both null, it
// returns xpath "." which gives us the current node when we use it to query the current
// node.

// value returned by p.ParseNode is already normalized, thus this
// normalizeAndSaveValue won't fail.
