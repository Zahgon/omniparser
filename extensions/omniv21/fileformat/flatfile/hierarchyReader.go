package flatfile

import (
	"github.com/antchfx/xpath"

	"github.com/jf-tech/omniparser/idr"
)

// HierarchyReader orchestrates reading, matching, and converting (to IDR) of
// data streams of various flat file formats that (potentially) contain hierarchically
// structured records.
type HierarchyReader struct {
	r               RecReader
	stack           []stackEntry
	target          *idr.Node
	targetXPathExpr *xpath.Expr
}

// NewHierarchyReader creates a new instance of a HierarchyReader.
func NewHierarchyReader(
	decls []RecDecl, recReader RecReader, targetXPathExpr *xpath.Expr) *HierarchyReader {
	_ = "STUB: not implemented"
	return nil
}

// Read orchestrates reading, matching, and converting (to IDR) of a data stream of
// a flat file format. Possible return values:
//   - (node, nil): a target node has been fetched successfully, ready for transformation.
//   - (nil, io.EOF): no more data to read, all operations completed successfully.
//   - (nil, ErrFewerThanMinOccurs): a record decl requires a min occurs but isn't satisified
//     by the data stream.
//   - (nil, ErrUnexpectedData): some unknown/unexpected data encountered that isn't described
//     by any of the record decls.
//   - (nil, other err): most likely IO failures.
func (r *HierarchyReader) Read() (*idr.Node, error) {
	_ = "STUB: not implemented"
	return nil,

		// This is just in case Release() isn't called by ingester.
		nil
}

// r.r.MoreUnprocessedData() has encounter some real IO failures.

// When the input is done, we still need to verified all the
// remaining decls' min occurs are satisfied. We can do so by
// simply keeping on moving to the next rec: we call recNext()
// once at a time - in case after the recNext() call, the reader
// yields another target node. We can safely do this (1 recNext()
// call at a time after we're told no more data) is because
// r.r.MoreUnprocessedData() should/will repeatedly return no more
// data after it declares so the first time.
// 1 is for the artificial root decl.
// If we don't have any more data, and our decl stack has been
// completed, then we're all done!!

// Now at this point, we know we have more unprocessed data.

// This means while all the rec decls' processings are done, we still
// have some unprocessed data.

// Note given we have unprocessed data, r.readRec should never return
// io.EOF. So any error encountered, we directly bail out.

// if no err returned from r.readRec, but node returned is nil, that means
// the current data isn't a match for the curRecEntry.recDecl. So the
// curRecEntry.recDecl instance is considered done.

// move onto the decl's next instance.

// the new idr node is a new instance of the current RecDecl thus when we add it to
// the IDR tree, we need to add it as a child of the current RecDecl's parent, thus
// adding it to stackTop(1), not (0).

// Release deallocates/recycles the cached IDR node. If the passed in IDR node happens to be
// the cached target node, we need to reset/clear the cached target node pointer.
func (r *HierarchyReader) Release(n *idr.Node) { _ = "STUB: not implemented"; return }

// readRec tries to read/match unprocessed data against the passed-in record decl.
func (r *HierarchyReader) readRec(recDecl RecDecl) (*idr.Node, error) {
	_ = "STUB: not implemented"
	// If the decl is a Group(), the matching should be using the recursive algorithm
	// to match the first-heir-in-line non-group descendent decl. If matched, the returned
	// IDR node should be of this group node. This logic is similar to the EDI segment
	// matching logic, essentially a greedy algo:
	// https://github.com/jf-tech/omniparser/blob/6802ed98d0e5325a6908ebbc6d2da0e4655ed125/extensions/omniv21/fileformat/edi/seg.go#L87
	return nil, nil
}

// We must have a non-group solid record to perform the match; if not, return
// nil for IDR, indicating no match, and nil for error.

// Now we have a solid record to perform match, let's call RecReader to do that.
// In case the recDecl is the solid non-group record itself, we can ask RecReader
// to perform the match and IDR node creation at the same time.

type stackEntry struct {
	recDecl  RecDecl   // the current stack entry's record decl
	recNode  *idr.Node // the current stack entry record's IDR node
	curChild int       // which child record is the current record is processing.
	occurred int       // how many instances the current record has encountered/processed.
}

const (
	initialStackDepth = 10
)

// stackTop returns the pointer to the 'frame'-th stack entry from the top.
// 'frame' is optional, if not specified, default 0 (aka the very top of
// the stack) is assumed. Note caller NEVER owns the memory of the returned
// entry, thus caller can use the pointer and its data values inside locally
// but should never cache/save it somewhere for later usage.
func (r *HierarchyReader) stackTop(frame ...int) *stackEntry { _ = "STUB: not implemented"; return nil }

// shrinkStack removes the top frame of the stack and returns the pointer to the NEW TOP
// FRAME to caller. Note caller NEVER owns the memory of the returned entry, thus caller can
// use the pointer and its data values inside locally but should never cache/save it somewhere
// for later usage.
func (r *HierarchyReader) shrinkStack() *stackEntry { _ = "STUB: not implemented"; return nil }

// growStack adds a new stack entry to the top of the stack.
func (r *HierarchyReader) growStack(e stackEntry) { _ = "STUB: not implemented"; return }

// recDone wraps up the processing of an instance of current record (which includes the processing
// of all the instances of its child records). recDone marks streaming target if necessary. If the
// number of instance occurrences is over the current record's max limit, recDone calls recNext to
// move to the next record in sequence; If the number of instances is still within max limit,
// recDone does no more action so the current record will remain on top of the stack and potentially
// process for more instances of this record. Note: recDone is potentially recursive:
//
//	recDone -> recNext -> recDone -> ...
func (r *HierarchyReader) recDone() { _ = "STUB: not implemented"; return }

// we're here because `cur.occurred >= cur.recDecl.MaxOccurs()`
// and the only path recNext() can fail is to have
// `cur.occurred < cur.recDecl.MinOccurs()`, which means
// the calling to recNext() from recDone() will never fail,
// assuming our file format specific validation makes sure min <= max.

// recNext is called when the top-of-stack (aka current) record is done its full processing and
// needs to move to the next record. If the current record has a subsequent sibling, that sibling
// will be the next record; If not, it indicates the current record's parent record is fully done
// its processing, thus parent's recDone is called. Note: recNext is potentially recursive:
//
//	recNext -> recDone -> recNext -> ...
func (r *HierarchyReader) recNext() error { _ = "STUB: not implemented"; return nil }

// ErrFewerThanMinOccurs indicates the input data doesn't have the required minimum
// number of instances for a particular record decl.
type ErrFewerThanMinOccurs struct {
	RecDecl       RecDecl
	ActualOcccurs int
}

// Error is to satisfy the error interface. Receivers of this error can/should consider
// constructing their own file format specific error based on the payload of this error.
func (e ErrFewerThanMinOccurs) Error() string { _ = "STUB: not implemented"; return "" }

// IsErrFewerThanMinOccurs tells whether a given err is of ErrFewerThanMinOccurs type.
func IsErrFewerThanMinOccurs(err error) bool { _ = "STUB: not implemented"; return false }

// ErrUnexpectedData indicates there is unprocessed and unexpected data from the inpput data
// stream that no record decl can match.
type ErrUnexpectedData struct{}

// IsErrUnexpectedData tells whether a given err is of ErrUnexpectedData type.
func IsErrUnexpectedData(err error) bool { _ = "STUB: not implemented"; return false }

// Error is to satisfy the error interface. Receivers of this error can/should consider
// constructing their own file format specific error based on the payload of this error.
func (e ErrUnexpectedData) Error() string { _ = "STUB: not implemented"; return "" }
