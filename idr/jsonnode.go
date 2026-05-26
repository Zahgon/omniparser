package idr

// JSONType is the type of JSON-specific Node.
// Note multiple JSONType can be bit-wise OR'ed together.
type JSONType uint

const (
	// JSONRoot is the type for the root Node in a JSON IDR tree.
	JSONRoot JSONType = 1 << iota
	// JSONObj is the type for a Node in a JSON IDR tree whose value is an object.
	JSONObj
	// JSONArr is the type for a Node in a JSON IDR tree whose value is an array.
	JSONArr
	// JSONProp is the type for a Node in a JSON IDR tree who is a property.
	JSONProp
	// JSONValueStr is the type for a Node in a JSON IDR tree who is a string value.
	JSONValueStr
	// JSONValueNum is the type for a Node in a JSON IDR tree who is a numeric value.
	JSONValueNum
	// JSONValueBool is the type for a Node in a JSON IDR tree who is a boolean value.
	JSONValueBool
	// JSONValueNull is the type for a Node in a JSON IDR tree who is a null value.
	JSONValueNull

	jsonTypeEnd
)

// String converts JSONType to a string.
func (jt JSONType) String() string { _ = "STUB: not implemented"; return "" }

// IsJSON checks if a Node is of JSON.
func IsJSON(n *Node) bool { _ = "STUB: not implemented"; return false }

// JSONTypeOf returns the JSONType of a Node.
// Note if the Node isn't of JSON, this function will panic.
func JSONTypeOf(n *Node) JSONType { _ = "STUB: not implemented"; return *new(JSONType) }

// IsJSONRoot checks if a given Node is of JSONRoot type.
func IsJSONRoot(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONObj checks if a given Node is of JSONObj type.
func IsJSONObj(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONArr checks if a given Node is of JSONArr type.
func IsJSONArr(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONProp checks if a given Node is of JSONProp type.
func IsJSONProp(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONValueStr checks if a given Node is of JSONValueStr type.
func IsJSONValueStr(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONValueNum checks if a given Node is of JSONValueNum type.
func IsJSONValueNum(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONValueBool checks if a given Node is of JSONValueBool type.
func IsJSONValueBool(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONValueNull checks if a given Node is of JSONValueNull type.
func IsJSONValueNull(n *Node) bool { _ = "STUB: not implemented"; return false }

// IsJSONValue checks if a given Node is of any JSON value types.
func IsJSONValue(n *Node) bool { _ = "STUB: not implemented"; return false }

// CreateJSONNode creates a JSON Node.
func CreateJSONNode(ntype NodeType, data string, jtype JSONType) *Node {
	_ = "STUB: not implemented"
	return nil
}
