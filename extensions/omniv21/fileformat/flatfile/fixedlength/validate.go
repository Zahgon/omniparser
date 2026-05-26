package fixedlength

type validateCtx struct {
	seenTarget bool
}

func (ctx *validateCtx) validateFileDecl(fileDecl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

// for easy of use and convenience, if no is_target=true envelope is specified, then
// the first one will be automatically designated as target envelope.

func (ctx *validateCtx) validateEnvelopeDecl(fqdn string, envelopeDecl *EnvelopeDecl) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *validateCtx) validateColumnDecl(fqdn string, colDecl *ColumnDecl) (err error) {
	_ = "STUB: not implemented"
	return nil
}
