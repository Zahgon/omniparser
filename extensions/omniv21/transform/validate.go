package transform

import (
	"github.com/jf-tech/omniparser/customfuncs"
)

type validateCtx struct {
	Decls            map[string]*Decl `json:"transform_declarations"`
	customFuncs      customfuncs.CustomFuncs
	customParseFuncs CustomParseFuncs // Deprecated.
	declHashes       map[string]string
}

// ValidateTransformDeclarations validates `transform_declarations` section of an omni schema and returns
// the `FINAL_OUTPUT` corresponding Decl.
func ValidateTransformDeclarations(
	schemaContent []byte, customFuncs customfuncs.CustomFuncs, customParseFuncs CustomParseFuncs) (*Decl, error) {
	_ = "STUB: not implemented"
	return nil,

		// We did json schema validation earlier, so this unmarshal guarantees to succeed.
		nil
}

// We did json schema validation earlier, so "FINAL_OUTPUT" must exist.

// In order to detect circular template references (e.g. template A has a reference to template B which
// has a reference to C and C has one back to A), we need to keep a template reference stack, starting
// from the root template 'FINAL_OUTPUT'. Everytime we see a template, we push its name onto the stack.
// and check if it has appeared before or not.
func (ctx *validateCtx) validateDecl(fqdn string, decl *Decl, templateRefStack []string) (*Decl, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctx *validateCtx) validateXPath(fqdn string, decl *Decl, templateRefStack []string) error {
	_ = "STUB: not implemented"
	return nil
}

// unlike `xpath` which is a constant string, `xpath_dynamic` value comes from the computation of
// regular decl, and it can be of a const/field/custom_func/template/external, so we need to parse
// and validate the decl as well.

func (ctx *validateCtx) validateObject(fqdn string, decl *Decl, templateRefStack []string) error {
	_ = "STUB: not implemented"
	return nil
}

// childName can contain '.' or '%', it needs to be escaped.

// Sort the `children` array for unit test snapshot stability.
// Given this schema parsing/loading is usually done infrequently, the sorting here shouldn't
// incur too much latency penalty for production code path.

func (ctx *validateCtx) validateArray(fqdn string, decl *Decl, templateRefStack []string) error {
	_ = "STUB: not implemented"
	return nil
}

// sort the `children` array for unit test snapshot stability.

func (ctx *validateCtx) validateCustomFunc(fqdn string, decl *Decl, templateRefStack []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *validateCtx) validateCustomParse(fqdn string, decl *Decl) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *validateCtx) validateTemplate(fqdn string, decl *Decl, templateRefStack []string) (*Decl, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// need to make a copy otherwise slice is passed by reference and append might alter
// the slice in place.

// Make a copy in case the template is referenced in multiple places.

// between the template site and the template itself, there can only be one decl with xpath/xpath_dynamic set.

func computeDeclHash(decl *Decl, declHashes map[string]string) string {
	_ = "STUB: not implemented"
	// We'd like to create a stable encoding of a decl then we can use it to lookup
	// in declHashes. If we find an existing entry, then use that entry's hash id as
	// the decl's hash. If we don't then create a new hash id for it and save into
	// declHashes.
	//
	// The key and difficulty is to have a STABLE encoding of a decl. Remember in
	// golang, the order of enumerating a map is non-deterministic, that makes the
	// problem somewhat hard. Luckily, we have json.Marshal, which according to golang
	// sorts the map's keys. So using json.Marshal gives us a stable encoding of a
	// struct.
	//
	// However, here is a problem. Decl has all the regular exported fields, as well
	// as those unexported runtime computation fields (such as `fqdn`, `kind`, even
	// `hash` itself). Now we're facing a dilemma:
	// - if we stick with the standard/built-in json marshaler for Decl, then those
	//   "hidden" computation fields won't be marshaled and that's bad for our unit
	//   test snapshots, in which we really want to see and ensure those computation
	//   fields' correctness.
	// - but if we do a custom json marshaler to include those computation fields,
	//   then here when we try to marshal a Decl into a string, that string would
	//   include those "hidden" fields. Guess what? By including `fqdn` in a Decl's
	//   encoding would make any two Decls unique no matter how identical they look
	//   alike, thus defeating the purpose of this decl hash computation.
	//
	// In golang we can't really switch json marshaler easily for a given type at
	// runtime (otherwise it would be easy: in unit tests, use custom json marshaler
	// to include those hidden fields; and in production code, use standard json
	// marshaler to ignore them). Solution:
	// - define the custom json marshaler for Decl to include those hidden files
	//   so unit tests are happy.
	// - here we first use deepCopy() to make a copy of the input Decl. Note
	//   deepCopy() only copies the public/exported fields.
	// - then use json marshaler to encode the new Decl copy into a stable json str.
	return ""
}

func linkParent(decl *Decl) { _ = "STUB: not implemented"; return }
