package idr

// removeLastFilterInXPath removes a filter from the tail end of an xpath, if there is a filter.
// e.g. removeLastFilterInXPath("/A/B") returns "/A/B"; removeLastFilterInXPath("/A/B[.='3']") return "/A/B"
func removeLastFilterInXPath(xpath string) string { _ = "STUB: not implemented"; return "" }

// Skip all non-quote runes. Note xpath doesn't allow escaped quotes inside quotes
// so this simple scan works.
