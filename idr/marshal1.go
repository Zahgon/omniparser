package idr

// j1NodePtrName returns a categorized name for a *Node pointer used in JSONify1.
func j1NodePtrName(n *Node) *string { _ = "STUB: not implemented"; return nil }

// J1NodeToInterface translates an *idr.Node and its subtree into a JSON-marshaling friendly
// interface{} that includes all the idr.Node internal fields, including tree pointers.
func J1NodeToInterface(n *Node) interface{} { _ = "STUB: not implemented"; return nil }

// JSONify1 json marshals a *Node verbatim. Mostly used in test for snapshotting.
func JSONify1(n *Node) string { _ = "STUB: not implemented"; return "" }
