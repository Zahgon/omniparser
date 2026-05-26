package fixedlength

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	fileFormatFixedLength = "fixed-length"
)

type fixedLengthFileFormat struct {
	schemaName               string
	autoGenEnvelopeNameIndex int
}

// NewFixedLengthFileFormat creates a FileFormat for fixed-length files.
func NewFixedLengthFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

type fixedLengthFormatRuntime struct {
	Decl  *FileDecl `json:"file_declaration"`
	XPath string
}

func (f *fixedLengthFileFormat) ValidateSchema(
	format string, schemaContent []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// err is already context formatted.

// JSON schema validation earlier guarantees Unmarshal success.

// err is already context formatted.

func (f *fixedLengthFileFormat) validateFileDecl(decl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *fixedLengthFileFormat) validateByHeaderFooter(decl *ByHeaderFooterDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *fixedLengthFileFormat) validateColumns(cols []*ColumnDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *fixedLengthFileFormat) CreateFormatReader(
	_ header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (f *fixedLengthFileFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
