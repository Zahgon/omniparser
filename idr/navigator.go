package idr

import (
	"github.com/antchfx/xpath"
)

type navigator struct {
	root, cur *Node
}

func (nav *navigator) Current() *Node { _ = "STUB: not implemented"; return nil }

func (nav *navigator) NodeType() xpath.NodeType {
	_ = "STUB: not implemented"
	return *new(xpath.NodeType)
}

func (nav *navigator) LocalName() string { _ = "STUB: not implemented"; return "" }

func (nav *navigator) Prefix() string { _ = "STUB: not implemented"; return "" }

func (nav *navigator) NamespaceURL() string { _ = "STUB: not implemented"; return "" }

func (nav *navigator) Value() string { _ = "STUB: not implemented"; return "" }

func (nav *navigator) Copy() xpath.NodeNavigator {
	_ = "STUB: not implemented"
	return *new(xpath.NodeNavigator)
}

func (nav *navigator) MoveToRoot() { _ = "STUB: not implemented"; return }

func (nav *navigator) MoveToParent() bool { _ = "STUB: not implemented"; return false }

func (nav *navigator) MoveToNextAttribute() bool { _ = "STUB: not implemented"; return false }

// if we are currently on an AttributeNode, move to the next AttributeNode if there is one.

// If we're not on an AttributeNode, then check its first child - because if there are
// AttributeNodes, they will always be packed first.

func (nav *navigator) MoveToChild() bool { _ = "STUB: not implemented"; return false }

// In xpath navigation, if we're on attribute, we will/should never move down to
// child of attribute (because there is none).

// this loop basically skips all the attribute nodes if any.

func (nav *navigator) MoveToFirst() bool { _ = "STUB: not implemented"; return false }

// once we're on attribute node, we're never asked to move around.

// move to the first node that is not attribute node.

func (nav *navigator) String() string { _ = "STUB: not implemented"; return "" }

func (nav *navigator) MoveToNext() bool { _ = "STUB: not implemented"; return false }

// If on attribute, we never move.

func (nav *navigator) MoveToPrevious() bool { _ = "STUB: not implemented"; return false }

// if on attribute, we never move.

func (nav *navigator) MoveTo(other xpath.NodeNavigator) bool {
	_ = "STUB: not implemented"
	return false
}

// Ensure *navigator implements xpath.NodeNavigator interface
var _ xpath.NodeNavigator = &navigator{}

func createNavigator(n *Node) *navigator { _ = "STUB: not implemented"; return nil }

func nodeFromIter(iter *xpath.NodeIterator) *Node { _ = "STUB: not implemented"; return nil }
