package xmljson

// EmptyValue is the
type EmptyValue any

var (
	EmptyValueNil    EmptyValue = nil
	EmptyValueString EmptyValue = ""
	EmptyValueMap    EmptyValue = &emptyMap
	emptyMap                    = make(map[string]any, 0)
)
