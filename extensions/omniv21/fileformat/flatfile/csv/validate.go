package csv

type validateCtx struct {
	seenTarget bool
}

func (ctx *validateCtx) validateFileDecl(fileDecl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

// for easy of use and convenience, if no is_target=true record is specified, then
// the first one will be automatically designated as target record.

func (ctx *validateCtx) validateRecordDecl(fqdn string, decl *RecordDecl) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func intPtr(v int) *int { _ = "STUB: not implemented"; return nil }

func (ctx *validateCtx) validateColumnDecl(fqdn string, prevDecl, decl *ColumnDecl) (err error) {
	_ = "STUB: not implemented"
	// If column.index not specified, then we'll use the previous column's index value + 1 unless
	// the column is the first column, then 1 will be used.
	// if column.index is explicitly specified, it will be honored.
	return nil
}
