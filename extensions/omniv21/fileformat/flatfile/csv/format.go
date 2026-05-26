package csv

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	fileFormatCSV = "csv2"
)

type csvFormat struct {
	schemaName string
}

// NewCSVFileFormat creates a FileFormat for 'csv2'.
func NewCSVFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

type csvFormatRuntime struct {
	Decl  *FileDecl `json:"file_declaration"`
	XPath string
}

func (f *csvFormat) ValidateSchema(
	format string, schemaContent []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// err is already context formatted.

// JSON schema validation earlier guarantees Unmarshal success.

// err is already context formatted.

func (f *csvFormat) validateFileDecl(decl *FileDecl) error { _ = "STUB: not implemented"; return nil }

func (f *csvFormat) CreateFormatReader(
	schemaHeader header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (f *csvFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
