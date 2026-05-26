package xml

import (
	"io"

	"github.com/jf-tech/omniparser/idr"
)

// ErrNodeReadingFailed indicates the reader fails to read out a complete non-corrupted
// XML element node. This is a fatal, non-continuable error.
type ErrNodeReadingFailed string

func (e ErrNodeReadingFailed) Error() string {
	_ = "STUB: not implemented"

	// IsErrNodeReadingFailed checks if the `err` is of ErrNodeReadingFailed type.
	return ""
}

func IsErrNodeReadingFailed(err error) bool { _ = "STUB: not implemented"; return false }

type reader struct {
	inputName string
	r         *idr.XMLStreamReader
}

func (r *reader) Read() (*idr.Node, error) { _ = "STUB: not implemented"; return nil, nil }

func (r *reader) Release(n *idr.Node) { _ = "STUB: not implemented"; return }

func (r *reader) IsContinuableError(err error) bool { _ = "STUB: not implemented"; return false }

func (r *reader) FmtErr(format string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *reader) fmtErrStr(format string, args ...interface{}) string {
	_ = "STUB: not implemented"
	return ""
}

// NewReader creates an FormatReader for XML file format.
func NewReader(inputName string, src io.Reader, xpath string) (*reader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
