package csv

import (
	"io"

	"github.com/antchfx/xpath"
	"github.com/jf-tech/go-corelib/ios"

	"github.com/jf-tech/omniparser/idr"
)

// ErrInvalidHeader indicates the header of the CSV input is corrupted, mismatched, or simply
// unreadable. This is a fatal, non-continuable error.
type ErrInvalidHeader string

func (e ErrInvalidHeader) Error() string {
	_ = "STUB: not implemented"

	// IsErrInvalidHeader checks if the `err` is of ErrInvalidHeader type.
	return ""
}

func IsErrInvalidHeader(err error) bool { _ = "STUB: not implemented"; return false }

type reader struct {
	inputName     string
	decl          *FileDecl
	xpath         *xpath.Expr
	r             *ios.LineNumReportingCsvReader
	headerChecked bool
}

func (r *reader) Read() (*idr.Node, error) { _ = "STUB: not implemented"; return nil, nil }

func (r *reader) checkHeader() error { _ = "STUB: not implemented"; return nil }

// the only possible error this jumpTo returns is io.EOF. if there is any reading error, we'll ignore
// because we really don't care about what's corrupted in a line. Now it's possible, but very very
// rarely, that the input reader's underlying media fails to read due memory/disk/IO issue. Since we
// can't reliably tease apart those failures from a simple line corruption failure, we'll choose to
// ignore them equally. And those underlying media failures most likely will repeat and cause subsequent
// read to fail, and then the reader will fail out entirely.
func (r *reader) jumpTo(rowIndex int) error { _ = "STUB: not implemented"; return nil }

func (r *reader) recordToNode(record []string) *idr.Node { _ = "STUB: not implemented"; return nil }

// - If actual record has more columns than declared in schema, we'll only use up to
//   what's declared in the schema;
// - conversely, if the actual record has fewer columns than declared in schema, we'll
//   use all that are in the record.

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

// NewReader creates an FormatReader for CSV file format.
func NewReader(inputName string, r io.Reader, decl *FileDecl, xpathStr string) (*reader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
