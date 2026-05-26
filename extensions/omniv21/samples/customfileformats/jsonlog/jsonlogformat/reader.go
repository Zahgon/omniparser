package jsonlogformat

import (
	"bufio"
	"io"

	"github.com/antchfx/xpath"

	"github.com/jf-tech/omniparser/idr"
)

// ErrLogReadingFailed indicates the reader fails to read out a complete non-corrupted
// log line. This is a fatal, non-continuable error.
type ErrLogReadingFailed string

func (e ErrLogReadingFailed) Error() string {
	_ = "STUB: not implemented"

	// IsErrLogReadingFailed checks if an err is of ErrLogReadingFailed type.
	return ""
}

func IsErrLogReadingFailed(err error) bool { _ = "STUB: not implemented"; return false }

type reader struct {
	inputName string
	r         *bufio.Reader
	line      int
	filter    *xpath.Expr
}

func (r *reader) Read() (*idr.Node, error) { _ = "STUB: not implemented"; return nil, nil }

// If we fail to read a log line out (permission issue, disk issue, whatever)
// there is really no point to continue anymore, thus wrap the error in this
// non-continuable error ErrLogReadingFailed.

// If we read out a log line fine, but unable to parse it, that shouldn't be
// a fatal error, thus not wrapping the error in non-continuable error
// ErrLogReadingFailed.

// Now we test this log-line-translated node (and its subtree) against the filter,
// if no match, then we'll move onto the next line.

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

// NewReader creates an FormatReader for this sample jsonlog file format.
func NewReader(inputName string, src io.Reader, filterXPath string) (*reader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
