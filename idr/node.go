package idr

import (
	"sync"
)

// NodeType is the type of Node in an IDR.
type NodeType uint

const (
	// DocumentNode is the type of the root Node in an IDR tree.
	DocumentNode NodeType = iota
	// ElementNode is the type of element Node in an IDR tree.
	ElementNode
	// TextNode is the type of text/data Node in an IDR tree.
	TextNode
	// AttributeNode is the type of attribute Node in an IDR tree.
	AttributeNode
)

// String converts NodeType to a string.
func (nt NodeType) String() string { _ = "STUB: not implemented"; return "" }

// Node represents a node of element/data in an IDR (intermediate data representation) ingested and created
// by the omniparser.
// Credit: this is by and large a copy and some adaptation from
// https://github.com/antchfx/xmlquery/blob/master/node.go. The reasons we want to have our own struct:
//   - one struct to represent XML/JSON/EDI/CSV/txt/etc. Vs antchfx's work have one struct (in each repo)
//     for each format.
//   - Node allocation recycling.
//   - more stability
type Node struct {
	// ID uniquely identifies a Node, whether it's newly created or recycled and reused from
	// the node allocation cache. Previously we sometimes used a *Node's pointer address as a
	// unique ID which isn't sufficiently unique any more given the introduction of using
	// sync.Pool for node allocation caching.
	ID int64

	Parent, FirstChild, LastChild, PrevSibling, NextSibling *Node

	Type NodeType
	Data string

	FormatSpecific interface{}
}

// Give test a chance to turn node caching on/off. Not exported; always caching in production code.
var nodeCaching = true
var nodePool sync.Pool

func allocNode() *Node { _ = "STUB: not implemented"; return nil }

func resetNodePool() { _ = "STUB: not implemented"; return }

func init() {
	resetNodePool()
}

// CreateNode creates a generic *Node.
func CreateNode(ntype NodeType, data string) *Node {
	_ = "STUB: not implemented"

	// Node out of pool has already been reset.
	return nil
}

var nodeID = int64(0)

func newNodeID() int64 { _ = "STUB: not implemented"; return 0 }

func (n *Node) reset() { _ = "STUB: not implemented"; return }

// InnerText returns a Node's children's texts concatenated.
// Note (in an XML IDR tree) none of the AttributeNode's text will be included.
func (n *Node) InnerText() string { _ = "STUB: not implemented"; return "" }

// AddChild adds 'n' as the new last child to 'parent'.
func AddChild(parent, n *Node) { _ = "STUB: not implemented"; return }

// RemoveAndReleaseTree removes a node and its subtree from an IDR tree it is in and
// release the resources (Node allocation) associated with the node and its subtree.
func RemoveAndReleaseTree(n *Node) { _ = "STUB: not implemented"; return }

func recycle(n *Node) { _ = "STUB: not implemented"; return }

// Have to save c.NextSibling before recycle(c) call or
// c.NextSibling would be wiped out during the call.
