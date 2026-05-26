package fixedlength

import (
	"io"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat"
	"github.com/jf-tech/omniparser/extensions/omniv21/transform"
	"github.com/jf-tech/omniparser/header"
)

const (
	fileFormatFixedLength = "fixedlength2"
)

type fixedLengthFormat struct {
	schemaName string
}

// NewFixedLengthFileFormat creates a FileFormat for 'fixedlength2'.
func NewFixedLengthFileFormat(schemaName string) fileformat.FileFormat {
	_ = "STUB: not implemented"
	return *new(fileformat.FileFormat)
}

type fixedLengthFormatRuntime struct {
	Decl  *FileDecl `json:"file_declaration"`
	XPath string
}

func (f *fixedLengthFormat) ValidateSchema(
	format string, schemaContent []byte, finalOutputDecl *transform.Decl) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// err is already context formatted.

// JSON schema validation earlier guarantees Unmarshal success.

// err is already context formatted.

func (f *fixedLengthFormat) validateFileDecl(decl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *fixedLengthFormat) CreateFormatReader(
	_ header.Header,
	name string,
	r io.Reader,
	runtime interface{}) (fileformat.FormatReader, error) {
	_ = "STUB: not implemented"
	return *new(fileformat.FormatReader), nil
}

func (f *fixedLengthFormat) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
