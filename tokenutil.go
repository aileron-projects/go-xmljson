package xmljson

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// attrName converts XML attribute token name to string.
//
// Examples (prefix="@", sep=":"):
//
//	foo="bar" --> @foo
//	ns:foo="bar" --> @ns:foo
//	xmlns:foo="bar" --> @xmlns:foo
//	xmlns="bar" --> @xmlns
func attrName(name xml.Name, prefix, sep string) string {
	if name.Space == "" {
		return prefix + name.Local
	}
	return prefix + name.Space + sep + name.Local
}

// tokenName returns name with namespace.
func tokenName(name xml.Name, sep string) string {
	if name.Space == "" {
		return name.Local
	}
	return name.Space + sep + name.Local
}

// restoreNamespace returns key string with namespace when possible.
// It splits the key string with nsSep into 2 parts and returns a string
// joining the 2 parts with a ":".
// If nsSep is not contained or retrieved namespace is empty,
// it returns the key string as-is.
//
// Example:
//
//	":", "ns:foo" --> "ns:foo"
//	":", "foo" --> "foo"
//	"_", "_foo" --> "_foo"
//	"_", "ns_foo" --> "ns:foo"
//	"", "ns_foo" --> "ns_foo"
func restoreNamespace(nsSep string, key string) string {
	if nsSep == ":" || nsSep == "" {
		return key
	}
	before, after, found := strings.Cut(key, nsSep)
	if found && before != "" {
		return before + ":" + after
	}
	return key
}

// valueToToken returns a [encoding/xml.Token] from the value.
// Supported types follow the [encoding/json.Token] which listed below.
// Unsupported types results in an error.
//
// Supported Types:
//   - nil
//   - string
//   - bool
//   - float64
//   - json.Number
func valueToToken(trimSpace bool, value any) (xml.Token, error) {
	switch v := value.(type) {
	case string:
		if trimSpace {
			v = strings.TrimSpace(v)
		}
		return xml.CharData(v), nil
	case bool:
		return xml.CharData(strconv.FormatBool(v)), nil
	case float64:
		return xml.CharData(strconv.FormatFloat(v, 'f', -1, 64)), nil
	case json.Number:
		return xml.CharData(v), nil
	case nil: // Keep empty
		return xml.CharData(nil), nil
	default:
		return nil, &Error{
			Type: typeDataType,
			Msg:  fmt.Sprintf("expect null, string, bool, float64 or number. got %T", value),
		}
	}
}
