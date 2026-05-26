package idr

import (
	"encoding/json"
	"io"

	"github.com/antchfx/xpath"
	"github.com/jf-tech/go-corelib/ios"
)

// JSONStreamReader is a streaming JSON to *Node reader.
type JSONStreamReader struct {
	r                          *ios.LineCountingReader
	d                          *json.Decoder
	xpathExpr, xpathFilterExpr *xpath.Expr
	root, cur, stream          *Node
}

// streamCandidateCheck checks if sp.cur is a potential stream candidate.
// Note even if sp.cur is marked, it only means it could potentially be the
// stream candidate, not guaranteed. E.g., say have a JSON doc looks like this:
//
//	{
//	   "x": {
//	      "a": 5
//	   },
//	   "y": {
//	      "a": 2
//	   }
//	}
//
// And our stream xpath is "/*/a[. < 4]".
// When the reader first encounters "x/a" node, it has the potential to be the
// stream candidate since it matches "/*/a". But we haven't finished processing
// the entire node, thus no way we know if the value of "a" would match the filter
// or not. So we have to mark it as a potential stream candidate and will let
// wrapUpCurAndTargetCheck to do the final check when the entire node of "/x/a"
// is ingested and processed, in which case, "/x/a" will be not be considered
// as stream target, but later "/x/b" will be.
func (sp *JSONStreamReader) streamCandidateCheck() { _ = "STUB: not implemented"; return }

// wrapUpCurAndTargetCheck wraps sp.cur node processing and also checks if the sp.cur is the stream
// candidate and if it is, then does a final check: a stream candidate is the target if:
// - If it has finished processing (sp.cur == sp.stream)
// - Either we don't have a stream filter xpath or the stream filter xpath matches.
func (sp *JSONStreamReader) wrapUpCurAndTargetCheck() *Node {
	_ = "STUB: not implemented"

	// No matter what outcome the wrapUpCurAndTargetCheck() is, the current node is done, and
	// we need to adjust sp.cur to its parent.
	return nil
}

// Only do stream target check if the finished cur node is the stream candidate

// This means while the sp.stream was marked as a stream candidate by the initial
// sp.streamCandidateCheck call, but now we've completed the construction of this
// node fully and discovered sp.xpathFilterExpr can't be satisfied, so this
// sp.stream isn't a target. To prevent future mismatch for other stream candidate,
// we need to remove it from Node tree completely. And reset sp.stream.

func (sp *JSONStreamReader) addElementChild(data string, jtype JSONType) {
	_ = "STUB: not implemented"
	return
}

func (sp *JSONStreamReader) addTextChild(tok interface{}) { _ = "STUB: not implemented"; return }

// Since the child being added is a value node, there won't be anything else
// added below it, so no need to advance sp.cur to child.

func (sp *JSONStreamReader) parseDelim(tok json.Delim) *Node { _ = "STUB: not implemented"; return nil }

// arr check needs to be before prop or root check because it's entirely
// possible sp.cur is a property or root whose value is array type - in that
// case we want the arr case to be hit first.

// if we see "{" inside an "[]", we create an anonymous object element node
// to host it.

// a "{" follows a property name, indicate this property's value is an
// object. Note we don't need to streamCandidateCheck here because we've
// already done the check when the property itself is processed.

// if we see "{" directly on root, make the root node an obj type container
// and do stream candidate check.

// Similarly, case order matters.

// if we see "[" inside an "[]" or directly on root, we create an anonymous
// arr element node to host it.

// Again, similarly we don't do streamCandidateCheck here since the check is already
// done when the property node is created.

// arr directly on root.

func (sp *JSONStreamReader) parseVal(tok json.Token) *Node {
	_ = "STUB: not implemented"

	// Note case order matters, because cur type could be prop|obj or root|obj, in those
	// cases, we want IsJSONObj case to be hit first.
	return nil
}

// Similarly, we want arr check before prop check.

// if parent is an array or root, so we're adding a value directly to
// the array or root, by creating an anonymous element node, then the
// value as text node underneath it.

// A value is directly setting on root. We need to do both stream candidate check
// and target check.

func (sp *JSONStreamReader) parse() (*Node, error) { _ = "STUB: not implemented"; return nil, nil }

// including io.EOF

// Read returns a *Node that matches the xpath streaming criteria.
func (sp *JSONStreamReader) Read() (*Node, error) {
	_ = "STUB: not implemented"
	// Because this is a streaming read, we need to release/remove last
	// stream node from the node tree to free up memory. If Release() is
	// called after Read() call, then sp.stream is already cleaned up;
	// adding this piece of code here just in case Release() isn't called.
	return nil, nil
}

// Release releases the *Node (and its subtree) that Read() has previously
// returned. Note even if Release is not explicitly called, next Read() call
// will still release the current streaming target node.
func (sp *JSONStreamReader) Release(n *Node) { _ = "STUB: not implemented"; return }

// AtLine returns the **rough** line number of the current JSON decoder.
func (sp *JSONStreamReader) AtLine() int { _ = "STUB: not implemented"; return 0 }

// NewJSONStreamReader creates a new instance of JSON streaming reader.
func NewJSONStreamReader(r io.Reader, xpathStr string) (*JSONStreamReader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
