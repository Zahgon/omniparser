package omniparser

import (
	"io"

	"github.com/jf-tech/omniparser/customfuncs"
	"github.com/jf-tech/omniparser/extensions/omniv21"
	v21 "github.com/jf-tech/omniparser/extensions/omniv21/customfuncs"
	"github.com/jf-tech/omniparser/header"
	"github.com/jf-tech/omniparser/schemahandler"
	"github.com/jf-tech/omniparser/transformctx"
)

// Schema is an interface that represents a schema used by omniparser.
// One instance of Schema is associated with one and only one schema.
// The instance of Schema can be reused for ingesting and transforming
// multiple input files/streams, as long as they are all intended for the
// same schema.
// Each ingestion/transform, however, needs a separate instance of
// Transform. A Transform must not be shared and reused across different
// input files/streams.
// While the same instance of Schema can be shared across multiple threads,
// Transform is not multi-thread safe. All operations on it must be done
// within the same go routine.
type Schema interface {
	NewTransform(name string, input io.Reader, ctx *transformctx.Ctx) (Transform, error)
	Header() header.Header
	Content() []byte
}

type schema struct {
	name    string
	header  header.Header
	content []byte
	handler schemahandler.SchemaHandler
}

// Extension allows user of omniparser to add new schema handlers, and/or new custom functions
// in addition to the builtin handlers and functions.
type Extension struct {
	CreateSchemaHandler       schemahandler.CreateFunc
	CreateSchemaHandlerParams interface{}
	CustomFuncs               customfuncs.CustomFuncs
}

var (
	defaultExt = Extension{
		// 'omni.2.1' extension
		CreateSchemaHandler: omniv21.CreateSchemaHandler,
		CustomFuncs:         customfuncs.Merge(customfuncs.CommonCustomFuncs, v21.OmniV21CustomFuncs),
	}
)

// NewSchema creates a new instance of Schema. Caller can use the optional Extensions for customization.
// NewSchema will scan through exts left to right to find the first extension with a schema handler (specified
// by CreateSchemaHandler field) that supports the input schema. If no ext provided or no ext with a handler
// that supports the schema, then NewSchema will fall back to builtin extension (currently for schema version
// 'omni.2.1'). If the input schema is still not supported by builtin extension, NewSchema will fail with
// ErrSchemaNotSupported. Each extension much be fully self-contained meaning all the custom functions it
// intends to use in the schemas supported by it must be included in the same extension.
func NewSchema(name string, schemaReader io.Reader, exts ...Extension) (Schema, error) {
	_ = "STUB: not implemented"
	return *new(Schema), nil
}

// validate the universal parser_settings header schema.

// The err from validation.SchemaValidate is already context formatted.

// parser_settings has just been json schema validated. so unmarshaling will not go wrong.

// The err from handler's CreateSchemaHandler is already ctxAwareErr formatted, so directly return.

// NewTransform creates and returns an instance of Transform for a given input stream.
func (s *schema) NewTransform(name string, input io.Reader, ctx *transformctx.Ctx) (Transform, error) {
	_ = "STUB: not implemented"
	return *new(Transform), nil
}

// If caller already specified a way to do context aware error formatting, use it;
// otherwise (vast majority cases), use the Ingester (which implements CtxAwareErr
// interface) created by the schema handler.

// Header returns the schema header.
func (s *schema) Header() header.Header {
	_ = "STUB: not implemented"

	// Content returns the schema content.
	return *new(header.Header)
}

func (s *schema) Content() []byte { _ = "STUB: not implemented"; return nil }
