package csv

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	fileFormatCSV = "csv"
)

type csvFileFormat struct {
	schemaName string
}

// NewCSVFileFormat creates a FileFormat for CSV.
func NewCSVFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

type csvFormatRuntime struct {
	Decl  *FileDecl `json:"file_declaration"`
	XPath string
}

func (f *csvFileFormat) ValidateSchema(
	format string, schemaContent []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// err is already context formatted.

// JSON schema validation earlier guarantees Unmarshal success.

// err is already context formatted.

func (f *csvFileFormat) validateFileDecl(decl *FileDecl) error {
	_ = "STUB: not implemented"
	// If header_row_index is specified, then it must be < data_row_index
	return nil
}

func (f *csvFileFormat) validateColumns(columns []Column) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *csvFileFormat) CreateFormatReader(
	_ header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (f *csvFileFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
