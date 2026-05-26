package csv

import (
	"regexp"

	"github.com/jf-tech/omniparser/extensions/omniv21/fileformat/flatfile"
)

// ColumnDecl describes a column of an csv record column.
type ColumnDecl struct {
	Name        string  `json:"name,omitempty"`
	Index       *int    `json:"index,omitempty"`        // 1-based. optional.
	LineIndex   *int    `json:"line_index,omitempty"`   // 1-based. optional
	LinePattern *string `json:"line_pattern,omitempty"` // optional

	linePatternRegexp *regexp.Regexp
}

func (c *ColumnDecl) lineMatch(lineIndex int, line *line, records []string, delim string) bool {
	_ = "STUB: not implemented"
	return false
}

// c.LineIndex is 1 based.

func (c *ColumnDecl) lineToColumnValue(line *line, records []string) string {
	_ = "STUB: not implemented"
	return ""
}

const (
	typeRecord = "record"
	typeGroup  = "record_group"
)

// RecordDecl describes an record of a csv/delimited input.
// If Rows/Header/Footer are all nil, then it defaults to Rows = 1.
// If Rows specified, then Header/Footer must be nil. (JSON schema validation will ensure this.)
// If Header is specified, Rows must be nil. (JSON schema validation will ensure this.)
// Footer is optional; If not specified, Header will be used for a single-line record matching.
type RecordDecl struct {
	Name     string        `json:"name,omitempty"`
	Rows     *int          `json:"rows,omitempty"`
	Header   *string       `json:"header,omitempty"`
	Footer   *string       `json:"footer,omitempty"`
	Type     *string       `json:"type,omitempty"`
	IsTarget bool          `json:"is_target,omitempty"`
	Min      *int          `json:"min,omitempty"`
	Max      *int          `json:"max,omitempty"`
	Columns  []*ColumnDecl `json:"columns,omitempty"`
	Children []*RecordDecl `json:"child_records,omitempty"`

	fqdn          string // fully hierarchical name to the record.
	childRecDecls []flatfile.RecDecl
	headerRegexp  *regexp.Regexp
	footerRegexp  *regexp.Regexp
}

func (r *RecordDecl) DeclName() string { _ = "STUB: not implemented"; return "" }

func (r *RecordDecl) Target() bool { _ = "STUB: not implemented"; return false }

func (r *RecordDecl) Group() bool { _ = "STUB: not implemented"; return false }

// MinOccurs defaults to 0. CSV/delimited input most common scenario is min=0/max=unbounded.
func (r *RecordDecl) MinOccurs() int { _ = "STUB: not implemented"; return 0 }

// MaxOccurs defaults to unbounded. CSV/delimited input most common scenario is min=0/max=unbounded.
func (r *RecordDecl) MaxOccurs() int { _ = "STUB: not implemented"; return 0 }

func (r *RecordDecl) ChildDecls() []flatfile.RecDecl { _ = "STUB: not implemented"; return nil }

func (r *RecordDecl) rowsBased() bool { _ = "STUB: not implemented"; return false }

// for header/footer based record, header must be specified; otherwise, it's rows based.

// rows() defaults to 1. csv/delimited most common scenario is rows-based single line record.
func (r *RecordDecl) rows() int { _ = "STUB: not implemented"; return 0 }

func (r *RecordDecl) matchHeader(line *line, records []string, delim string) bool {
	_ = "STUB: not implemented"
	return false
}

// Footer is optional. If not specified, it always matches. Thus for a header/footer record,
// if the footer isn't specified, it effectively becomes a single-row record matched by header,
// given that after the header matches a line, matchFooter is called on the same line.
func (r *RecordDecl) matchFooter(line *line, records []string, delim string) bool {
	_ = "STUB: not implemented"
	return false
}

func matchLine(re *regexp.Regexp, line *line, records []string, delim string) bool {
	_ = "STUB: not implemented"
	return false
}

func toFlatFileRecDecls(rs []*RecordDecl) []flatfile.RecDecl { _ = "STUB: not implemented"; return nil }

// FileDecl describes csv/delimited schema `file_declaration` setting.
type FileDecl struct {
	Delimiter           string        `json:"delimiter,omitempty"`
	ReplaceDoubleQuotes bool          `json:"replace_double_quotes,omitempty"`
	Records             []*RecordDecl `json:"records,omitempty"`
}
