package idr

import (
	"encoding/xml"
	"io"

	"github.com/antchfx/xpath"
)

// XMLStreamReader is a streaming XML to *Node reader.
type XMLStreamReader struct {
	d                          *xml.Decoder
	space2prefix               map[string]string
	xpathExpr, xpathFilterExpr *xpath.Expr
	root, cur, stream          *Node
	err                        error
}

// streamCandidateCheck checks if sp.cur is a potential stream candidate.
// See more details/explanation in JSONStreamReader.streamCandidateCheck.
func (sp *XMLStreamReader) streamCandidateCheck() { _ = "STUB: not implemented"; return }

// wrapUpCurAndTargetCheck wraps sp.cur node processing and also checks if the sp.cur is the stream
// candidate and if it is, then does a final check: a stream candidate is the target if:
// - If it has finished processing (sp.cur == sp.stream)
// - Either we don't have a stream filter xpath or the stream filter xpath matches.
func (sp *XMLStreamReader) wrapUpCurAndTargetCheck() *Node {
	_ = "STUB: not implemented"

	// No matter what outcome the wrapUpCurAndTargetCheck() is, the current node is done, and
	// we need to adjust sp.cur to its parent.
	return nil
}

// Only do stream target check if the finished cur node is the stream candidate

// This means while the sp.stream was marked as stream candidate by the initial
// sp.xpathExpr matching, now we've completed the construction of this node fully and
// discovered sp.xpathFilterExpr can't be satisfied, so this sp.stream isn't a
// stream target. To prevent future mismatch for other stream candidate, we need to
// remove it from Node tree completely. And reset sp.stream.

func (sp *XMLStreamReader) updateNamespaces(attrs []xml.Attr) {
	_ = "STUB: not implemented"
	// https://www.w3.org/TR/xml-names/#scoping-defaulting
	return
}

// addNonTextChild creates an XML node of a given type and put it as a child of sp.cur.
// If the call succeeds, sp.cur will be advanced to the newly created child node.
func (sp *XMLStreamReader) addNonTextChild(ntype NodeType, tok interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// If default namespace is declared at root such as `<root xmlns="uri://blah">`, then
// for nodes such as "<abc>", its xml.Name returned by xml.Decoder would look like this:
//   xml.Name.Space = "uri://blah"
//   xml.Name.Local = "abc"
// We need to do a look-up to find out what the corresponding namespace prefix is.
// If no namespace whatsoever is declared, then xml.Name.Space returned by xml.Decoder
// is empty. No namespace prefix lookup is needed.

// When xml.Decoder returns xml.Name for attributes, there are two cases:
// 1. normal attributes: it follows the same namespace prefix/URI rules that
// the returned xml.Name.Space contains the full URI of an attribute namespace,
// if any; and xml.Name.Local contains the actual attribute name.
// 2. namespace declaration attributes: these attributes are usually at the root
// level and look like this:
//  <lb0:library xmlns:lb0="uri://xyz">
//    ...
//  </lb0:library>
// Here we have a namespace declaration attribute, specifying for the rest of the XML
// doc we expect to see namespace prefix 'lb0' mapped to URI 'uri://xyz'. When this
// attribute 'xmlns:lb0' is returned by xml.Decoder, the xml.Name would be:
//   xml.Name.Space = "xmlns"
//   xml.Name.Local = "lb0"
// This is the exception case where you won't be able to find a prefix for namespace
// "xmlns". As such, we'll keep "xmlns" as prefix and URI as "".

// For others (element nodes), a namespace URI to prefix lookup failure means we have
// an undeclared namespace prefix. It's a fatal error.

// addTextChild creates an XML node of TextNode type and put it as a child of sp.cur.
// Note given we never adds anything below a TextNode, addTextChild does NOT advance
// sp.cur to the newly created child.
func (sp *XMLStreamReader) addTextChild(text string) { _ = "STUB: not implemented"; return }

func (sp *XMLStreamReader) parse() (*Node, error) { _ = "STUB: not implemented"; return nil, nil }

// including io.EOF

// Remember sp.addNonTextChild auto advances sp.cur to the newly added child node
// and sp.addTextChild doesn't. In this case, we're done with attr node and its
// text node creation and there will be nothing more to be added below it, so back off.

// Read returns a *Node that matches the xpath streaming criteria.
func (sp *XMLStreamReader) Read() (n *Node, err error) { _ = "STUB: not implemented"; return nil, nil }

// Because this is a streaming read, we need to remove the last
// stream node from the node tree to free up memory. If Release()
// is called after Read() call, then sp.stream is already cleaned up;
// adding this piece of code here just in case Release() isn't called.

// Release releases the *Node (and its subtree) that Read() has previously
// returned. Note even if Release is not explicitly called, next Read() call
// will still release the current streaming target node.
func (sp *XMLStreamReader) Release(n *Node) { _ = "STUB: not implemented"; return }

// AtLine returns the **rough** line number of the current XML decoder.
func (sp *XMLStreamReader) AtLine() int {
	_ = "STUB: not implemented"
	// Given all the libraries are of fixed versions in go modules, we're fine.
	// If in the future, something changes and breaks due to library upgrade,
	// we'll have test failures to remind us to fix.
	return 0
}

// NewXMLStreamReader creates a new instance of XML streaming reader.
func NewXMLStreamReader(r io.Reader, xpathStr string) (*XMLStreamReader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If the original xpath is valid, then this xpath with last filter removed gotta
// be valid as well. So no error checking.

// http://www.w3.org/XML/1998/namespace is bound by definition to the prefix xml.
