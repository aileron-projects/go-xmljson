package xmljson

import "errors"

const (
	typeEmptyValue = "empty value"    // invalid empty value
	typeDataType   = "data type"      // invalid data type
	typeJSONStruct = "json structure" // invalid json structure
	typeJSONEncode = "json encode"    // json encode error
	typeJSONDecode = "json decode"    // json decode error
	typeXMLEncode  = "xml encode"     // xml encode error
	typeXMLDecode  = "xml decode"     // xml decode error
)

type Error struct {
	Inner error  // Inner is the inner error.
	Type  string // Type is the error type.
	Msg   string // Msg is the error message.
}

func (e *Error) Unwrap() error {
	return e.Inner
}

func (e *Error) Error() string {
	s := "go-xmljson/xmljson: " + e.Type + ":"
	if e.Msg != "" {
		s += " " + e.Msg
	}
	if e.Inner != nil {
		s = s + " [" + e.Inner.Error() + "]"
	}
	return s
}

func (e *Error) Is(err error) bool {
	for err != nil {
		ee, ok := err.(*Error)
		if ok {
			return e.Type == ee.Type
		}
		err = errors.Unwrap(err)
	}
	return false
}
