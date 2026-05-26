package idr

import (
	"errors"

	"github.com/antchfx/xpath"
)

var (
	// ErrNoMatch is returned when not a single matched node can be found.
	ErrNoMatch = errors.New("no match")
	// ErrMoreThanExpected is returned when more than expected matched nodes are found.
	ErrMoreThanExpected = errors.New("more than expected matched")
)

const (
	// DisableXPathCache disables caching xpath compilation when MatchAll/MatchSingle
	// are called. Useful when caller knows the xpath string isn't cache-able (such as
	// containing unique IDs, timestamps, etc.) which would otherwise cause the xpath
	// compilation cache grow unbounded.
	DisableXPathCache = uint(1) << iota
)

func loadXPathExpr(exprStr string, flags []uint) (*xpath.Expr, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// QueryIter initiates an xpath query specified by 'expr' against an IDR tree rooted at 'n'.
func QueryIter(n *Node, expr *xpath.Expr) *xpath.NodeIterator {
	_ = "STUB: not implemented"
	return nil
}

// MatchAny returns true if the xpath query 'expr' against an IDR tree rooted at 'n' yields any result.
func MatchAny(n *Node, expr *xpath.Expr) bool { _ = "STUB: not implemented"; return false }

// MatchAll returns all the matched nodes by an xpath query 'exprStr' against an IDR tree rooted at 'n'.
func MatchAll(n *Node, exprStr string, flags ...uint) ([]*Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// MatchSingle returns one and only one matched node by an xpath query 'exprStr' against an IDR tree rooted
// at 'n'. If no matching node is found, ErrNoMatch is returned; if more than one matching nodes are found,
// ErrMoreThanExpected is returned.
func MatchSingle(n *Node, exprStr string, flags ...uint) (*Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
