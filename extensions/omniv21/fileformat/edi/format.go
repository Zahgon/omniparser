package edi

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	fileFormatEDI = "edi"
)

type ediFileFormat struct {
	schemaName string
}

// NewEDIFileFormat creates a FileFormat for EDI.
func NewEDIFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

type ediFormatRuntime struct {
	Decl  *FileDecl `json:"file_declaration"`
	XPath string
}

func (f *ediFileFormat) ValidateSchema(
	format string, schemaContent []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// err is already context formatted.

// JSON schema validation earlier guarantees Unmarshal success.

// err is already context formatted.

func (f *ediFileFormat) validateFileDecl(decl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *ediFileFormat) CreateFormatReader(
	_ header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (f *ediFileFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
