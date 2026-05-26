package edi

import (
	"bufio"
	"io"
)

// ErrInvalidEDI indicates the EDI content is corrupted. This is a fatal, non-continuable error.
type ErrInvalidEDI string

func (e ErrInvalidEDI) Error() string {
	_ = "STUB: not implemented"

	// IsErrInvalidEDI checks if the `err` is of ErrInvalidEDI type.
	return ""
}

func IsErrInvalidEDI(err error) bool { _ = "STUB: not implemented"; return false }

// RawSegElem represents an element or a component of a raw segment of an EDI document.
type RawSegElem struct {
	// ElemIndex is 1-based element index of this data inside the segment.
	ElemIndex int
	// CompIndex is 1-based component index of this data inside the element.
	CompIndex int
	// Data contains the element or component data.
	// WARNING: the data is just a slice of the raw input, not a copy - so no modification!
	// WARNING: data isn't unescaped if escaping sequence (release_character) is used; to
	//          unescape, use strs.ByteUnescape.
	Data []byte
}

// RawSeg represents a raw segment of an EDI document.
type RawSeg struct {
	valid bool         // only for internal use.
	Name  string       // name of the segment, e.g. 'ISA', 'GS', etc.
	Raw   []byte       // the raw data of the entire segment, including segment delimiter. not owned, no mod!
	Elems []RawSegElem // all the broken down pieces of elements/components of the segment.
}

const (
	defaultElemsPerSeg  = 32 // default # of elements per segment
	defaultCompsPerElem = 8  // default # of components per element
	defaultRepsPerElem  = 4  // default # of repetitions per element
)

func newRawSeg() RawSeg {
	_ = "STUB: not implemented"

	// don't want to over-allocate (defaultElemsPerSeg * defaultCompsPerElem), since
	// most EDI segments don't have equal number of components for each element --
	// using defaultElemsPerSeg is probably good enough.
	return *new(RawSeg)
}

func resetRawSeg(raw *RawSeg) { _ = "STUB: not implemented"; return }

func runeCountAndHasOnlyCRLF(b []byte) (int, bool) { _ = "STUB: not implemented"; return 0, false }

var (
	crBytes = []byte("\r")
	lfBytes = []byte("\n")
)

type strPtrByte struct {
	strptr *string
	b      []byte
}

func newStrPtrByte(strptr *string) strPtrByte { _ = "STUB: not implemented"; return *new(strPtrByte) }

// NonValidatingReader is an EDI segment reader that only reads out raw segments (its elements and components)
// directly without doing any segment structural/hierarchical validation.
type NonValidatingReader struct {
	scanner            *bufio.Scanner
	segDelim           strPtrByte
	elemDelim          strPtrByte
	compDelim          strPtrByte
	repDelim           strPtrByte
	releaseChar        strPtrByte
	runeBegin, runeEnd int
	segCount           int
	rawSeg             RawSeg
}

// Read returns a raw segment of an EDI document. Note all the []byte are not a copy, so READONLY,
// no modification.
func (r *NonValidatingReader) Read() (RawSeg, error) {
	_ = "STUB: not implemented"
	return *new(RawSeg), nil
}

// In rare occasions inputs are not strict EDI per se - they sometimes have trailing empty lines
// with only CR and/or LF. Let's be not so strict and ignore those lines.

// We are here because:
// 1. we find next token (i.e. segment), great, let's process it, OR
// 2. r.scanner.Scan() returns false, and it's EOF (note scanner never returns EOF, it just returns false
//    on Scan() and Err() returns nil). We need to return EOF, OR
// 3. r.scanner.Scan() returns false Err() returns err, need to return the `err` wrapped.

func (r *NonValidatingReader) readToken(token []byte, rawSeg *RawSeg) error {
	_ = "STUB: not implemented"

	// Remember the token is a reference into the actual scanner, so do not modify.
	return nil
}

// First we need to "drop" the trailing segment delimiter.

// In rare occasions, input uses '\n' as segment delimiter, but '\r' somehow
// gets included as well (more common in business platform running on Windows)
// Drop that '\r' as well.

// If an element value contains repetition delimiters, that value is really a concatenation
// of multiple element values.

// if we don't have comp delimiter, treat the entire element as one component.

// while (element) index in schema starts with 1, it actually refers to the first element
// AFTER the seg name element, thus we can use i as ElemIndex directly.

// comp_index always starts with 1

// RuneBegin returns the current reader's beginning rune position.
func (r *NonValidatingReader) RuneBegin() int {
	_ = "STUB: not implemented"

	// RuneEnd returns the current reader's ending rune position.
	return 0
}

func (r *NonValidatingReader) RuneEnd() int {
	_ = "STUB: not implemented"

	// SegCount returns the current reader's segment count.
	return 0
}

func (r *NonValidatingReader) SegCount() int {
	_ = "STUB: not implemented"

	// NewNonValidatingReader creates an instance of NonValidatingReader.
	return 0
}

func NewNonValidatingReader(r io.Reader, decl *FileDecl) *NonValidatingReader {
	_ = "STUB: not implemented"
	return nil
}
