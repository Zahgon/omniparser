package fixedlength

// ByHeaderFooterDecl contains the header and footer regexp patterns for a `by_header_footer` envelope.
type ByHeaderFooterDecl struct {
	Header string `json:"header"`
	Footer string `json:"footer"`
}

// ColumnDecl describes fixed-length envelope column settings for omniparser reader.
type ColumnDecl struct {
	Name        string  `json:"name"`
	StartPos    int     `json:"start_pos"` // 1-based. and rune-based.
	Length      int     `json:"length"`    // rune-based length.
	LinePattern *string `json:"line_pattern"`
}

func (c *ColumnDecl) lineMatch(line []byte) bool { _ = "STUB: not implemented"; return false }

// validated in validation code.

func (c *ColumnDecl) lineToColumnValue(line []byte) string {
	_ = "STUB: not implemented"
	// StartPos is 1-based and its value >= 1 guaranteed by json schema validation done earlier.
	return ""
}

// First chop off the prefix prior to c.StartPos

// Then from that position, count c.Length runes and that's the string value we need.

// EnvelopeDecl describes fixed-length envelope settings for omniparser reader.
type EnvelopeDecl struct {
	Name           *string             `json:"name"`
	ByHeaderFooter *ByHeaderFooterDecl `json:"by_header_footer"`
	ByRows         *int                `json:"by_rows"`
	NotTarget      bool                `json:"not_target"`
	Columns        []*ColumnDecl       `json:"columns"`
}

func (e *EnvelopeDecl) byRows() int { _ = "STUB: not implemented"; return 0 }

// FileDecl describes fixed-length specific schema settings for omniparser reader.
type FileDecl struct {
	Envelopes []*EnvelopeDecl `json:"envelopes"`
}

type envelopeType int

const (
	envelopeTypeByRows envelopeType = iota
	envelopeTypeByHeaderFooter
)

func (f *FileDecl) envelopeType() envelopeType {
	_ = "STUB: not implemented"
	return *new(envelopeType)
}
