package omniv21

import (
	"github.com/jf-tech/omniparser/customfuncs"
	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/idr"
	"github.com/jf-tech/omniparser/schemahandler"
	"github.com/jf-tech/omniparser/transformctx"
)

type rawRecord struct {
	node *idr.Node
}

func (rr *rawRecord) Raw() interface{} {
	_ = "STUB: not implemented"

	// Checksum returns a stable MD5(v3) hash of the rawRecord.
	return nil
}

func (rr *rawRecord) Checksum() string { _ = "STUB: not implemented"; return "" }

type ingester struct {
	finalOutputDecl  *transform.Decl
	customFuncs      customfuncs.CustomFuncs
	customParseFuncs transform.CustomParseFuncs // Deprecated.
	ctx              *transformctx.Ctx
	reader           fileformat.FormatReader
	rawRecord        rawRecord
}

// Read ingests a raw record from the input stream, transforms it according the given schema and return
// the raw record, transformed JSON bytes.
func (g *ingester) Read() (schemahandler.RawRecord, []byte, error) {
	_ = "STUB: not implemented"
	return *new(schemahandler.RawRecord), nil, nil
}

// Read() supposed to have already done CtxAwareErr error wrapping. So directly return.

// ParseNode() error not CtxAwareErr wrapped, so wrap it.
// Note errs.ErrorTransformFailed is a continuable error.

func (g *ingester) IsContinuableError(err error) bool { _ = "STUB: not implemented"; return false }

func (g *ingester) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (g *ingester) fmtErrStr(format string, args ...interface{}) string {
	_ = "STUB: not implemented"
	return ""
}
