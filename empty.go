package xmljson

// EmptyValue is the JSON value used to represent empty XML elements.
type EmptyValue any

var (
	EmptyValueNil    EmptyValue = nil
	EmptyValueString EmptyValue = ""
	EmptyValueMap    EmptyValue = &emptyMap
	emptyMap                    = make(map[string]any, 0)
)
