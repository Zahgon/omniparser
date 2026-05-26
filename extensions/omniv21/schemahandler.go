package omniv21

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/schemahandler"
	"github.com/jf-tech/omniparser/transformctx"
)

const (
	version = "omni.2.1"
)

// CreateParams allows user of this 'omni.2.1' schema handler to provide creation customization.
type CreateParams struct {
	CustomFileFormats []fileformat.FileFormat
	// Deprecated.
	CustomParseFuncs transform.CustomParseFuncs
}

// CreateSchemaHandler parses, validates and creates an omni-schema based handler.
func CreateSchemaHandler(ctx *schemahandler.CreateCtx) (schemahandler.SchemaHandler, error) {
	_ = "STUB: not implemented"
	return *new(schemahandler.SchemaHandler), nil
}

// First do a `transform_declarations` json schema validation

// err is already context formatted.

// error from FileFormat is already context formatted.

func customParseFuncs(ctx *schemahandler.CreateCtx) transform.CustomParseFuncs {
	_ = "STUB: not implemented"
	return *new(transform.CustomParseFuncs)
}

func fileFormats(ctx *schemahandler.CreateCtx) []fileformat.FileFormat {
	_ = "STUB: not implemented"
	return nil
}

// If caller specifies a list of custom FileFormats, we'll give them priority
// over builtin ones.

type schemaHandler struct {
	ctx             *schemahandler.CreateCtx
	fileFormat      fileformat.FileFormat
	formatRuntime   interface{}
	finalOutputDecl *transform.Decl
}

func (h *schemaHandler) NewIngester(ctx *transformctx.Ctx, input io.Reader) (schemahandler.Ingester, error) {
	_ = "STUB: not implemented"
	return *new(schemahandler.Ingester), nil
}
