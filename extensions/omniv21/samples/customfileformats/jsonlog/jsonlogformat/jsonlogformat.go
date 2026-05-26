package jsonlogformat

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	// FileFormatJSONLog is the constant for this special/sample file format.
	FileFormatJSONLog = "jsonlog"
)

type jsonLogFileFormat struct {
	schemaName string
}

// NewJSONLogFileFormat creates a new FileFormat for this special/sample jsonlog.
func NewJSONLogFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

func (p *jsonLogFileFormat) ValidateSchema(
	format string, _ []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *jsonLogFileFormat) CreateFormatReader(
	_ header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (p *jsonLogFileFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
