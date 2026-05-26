package idr

// XMLSpecific contains XML IDR Node specific information such as namespace.
type XMLSpecific struct {
	NamespacePrefix string
	NamespaceURI    string
}

// IsXML checks if a Node is of XML.
func IsXML(n *Node) bool { _ = "STUB: not implemented"; return false }

// XMLSpecificOf returns the XMLSpecific field of a Node.
// Note if the Node isn't of XML, this function will panic.
func XMLSpecificOf(n *Node) XMLSpecific { _ = "STUB: not implemented"; return *new(XMLSpecific) }

// CreateXMLNode creates an XML Node.
func CreateXMLNode(ntype NodeType, data string, xmlSpecific XMLSpecific) *Node {
	_ = "STUB: not implemented"
	return nil
}
