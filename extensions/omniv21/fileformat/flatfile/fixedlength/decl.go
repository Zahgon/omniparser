package fixedlength

import (
	"regexp"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat/flatfile"
)

// ColumnDecl describes a column of an envelope.
type ColumnDecl struct {
	Name        string  `json:"name,omitempty"`
	StartPos    int     `json:"start_pos,omitempty"`  // 1-based. and rune-based.
	Length      int     `json:"length,omitempty"`     // rune-based length.
	LineIndex   *int    `json:"line_index,omitempty"` // 1-based.
	LinePattern *string `json:"line_pattern,omitempty"`

	linePatternRegexp *regexp.Regexp
}

func (c *ColumnDecl) lineMatch(lineIndex int, line []byte) bool {
	_ = "STUB: not implemented"
	return false
}

// c.LineIndex is 1 based.

func (c *ColumnDecl) lineToColumnValue(line []byte) string {
	_ = "STUB: not implemented"
	// StartPos is 1-based and its value >= 1 guaranteed by json schema validation done earlier.
	return ""
}

// First chop off the prefix prior to c.StartPos

// Then from that position, count c.Length runes and that's the string value we need.
// Note if c.Length is longer than what's left in the line, we'll simply take all of
// the remaining line (and no error here, since we haven't yet seen a useful case where
// we need to be excessively strict.)

const (
	typeEnvelope = "envelope"
	typeGroup    = "envelope_group"
)

// EnvelopeDecl describes an envelope of a fixed-length input.
// If Rows/Header/Footer are all nil, then it defaults to Rows = 1.
// If Rows specified, then Header/Footer must be nil. (JSON schema validation will ensure this.)
// If Header is specified, Rows must be nil. (JSON schema validation will ensure this.)
// Footer is optional; If not specified, Header will be used for a single-line envelope matching.
type EnvelopeDecl struct {
	Name     string          `json:"name,omitempty"`
	Rows     *int            `json:"rows,omitempty"`
	Header   *string         `json:"header,omitempty"`
	Footer   *string         `json:"footer,omitempty"`
	Type     *string         `json:"type,omitempty"`
	IsTarget bool            `json:"is_target,omitempty"`
	Min      *int            `json:"min,omitempty"`
	Max      *int            `json:"max,omitempty"`
	Columns  []*ColumnDecl   `json:"columns,omitempty"`
	Children []*EnvelopeDecl `json:"child_envelopes,omitempty"`

	fqdn          string // fully hierarchical name to the envelope.
	childRecDecls []flatfile.RecDecl
	headerRegexp  *regexp.Regexp
	footerRegexp  *regexp.Regexp
}

func (e *EnvelopeDecl) DeclName() string { _ = "STUB: not implemented"; return "" }

func (e *EnvelopeDecl) Target() bool { _ = "STUB: not implemented"; return false }

func (e *EnvelopeDecl) Group() bool { _ = "STUB: not implemented"; return false }

// MinOccurs defaults to 0. Fixed-length input most common scenario is min=0/max=unbounded.
func (e *EnvelopeDecl) MinOccurs() int { _ = "STUB: not implemented"; return 0 }

// MaxOccurs defaults to unbounded. Fixed-length input most common scenario is min=0/max=unbounded.
func (e *EnvelopeDecl) MaxOccurs() int { _ = "STUB: not implemented"; return 0 }

func (e *EnvelopeDecl) ChildDecls() []flatfile.RecDecl { _ = "STUB: not implemented"; return nil }

func (e *EnvelopeDecl) rowsBased() bool { _ = "STUB: not implemented"; return false }

// for header/footer based envelope, header must be specified; otherwise, it's rows based.

// rows() defaults to 1. Fixed-length input most common scenario is rows-based single line envelope.
func (e *EnvelopeDecl) rows() int { _ = "STUB: not implemented"; return 0 }

func (e *EnvelopeDecl) matchHeader(line []byte) bool { _ = "STUB: not implemented"; return false }

// Footer is optional. If not specified, it always matches. Thus for a header/footer envelope,
// if the footer isn't specified, it effectively becomes a single-row envelope matched by header,
// given that after the header matches a line, matchFooter is called on the same line.
func (e *EnvelopeDecl) matchFooter(line []byte) bool { _ = "STUB: not implemented"; return false }

func toFlatFileRecDecls(es []*EnvelopeDecl) []flatfile.RecDecl {
	_ = "STUB: not implemented"
	return nil
}

// FileDecl describes fixed-length schema `file_declaration` setting.
type FileDecl struct {
	Envelopes []*EnvelopeDecl `json:"envelopes,omitempty"`
}
