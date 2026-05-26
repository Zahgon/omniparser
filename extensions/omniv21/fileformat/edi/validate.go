package edi

type ediValidateCtx struct {
	seenTarget bool
}

func (ctx *ediValidateCtx) validateFileDecl(fileDecl *FileDecl) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *ediValidateCtx) validateSegDecl(segFQDN string, segDecl *SegDecl) error {
	_ = "STUB: not implemented"
	return nil
}
