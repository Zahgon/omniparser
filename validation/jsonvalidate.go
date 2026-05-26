package validation

//go:generate sh -c "go run gen/gen.go -json parserSettings.json -varname JSONSchemaParserSettings > ./parserSettings.go"

// SchemaValidate validates a schema based on its JSON schema. Any validation error, if
// present, is context formatted, i.e. schema name is prefixed in the error msg.
func SchemaValidate(schemaName string, schemaContent []byte, jsonSchema string) error {
	_ = "STUB: not implemented"
	return nil
}
