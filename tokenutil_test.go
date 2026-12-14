package xmljson

import (
	"encoding/json"
	"encoding/xml"
	"reflect"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestAttrName(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		name        xml.Name
		prefix, sep string
		out         string
	}{
		"case01": {xml.Name{Space: "", Local: "foo"}, "@", ":", "@foo"},
		"case02": {xml.Name{Space: "ns", Local: "foo"}, "@", ":", "@ns:foo"},
		"case03": {xml.Name{Space: "ns", Local: "foo"}, "@", "_", "@ns_foo"},
		"case04": {xml.Name{Space: "xmlns", Local: "foo"}, "@", ":", "@xmlns:foo"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			out := attrName(tc.name, tc.prefix, tc.sep)
			tester.AssertEqual(t, tc.out, out)
		})
	}
}

func TestTokenName(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		name xml.Name
		sep  string
		out  string
	}{
		"case01": {xml.Name{Space: "", Local: "foo"}, ":", "foo"},
		"case02": {xml.Name{Space: "ns", Local: "foo"}, ":", "ns:foo"},
		"case03": {xml.Name{Space: "ns", Local: "foo"}, "_", "ns_foo"},
		"case04": {xml.Name{Space: "xmlns", Local: "foo"}, ":", "xmlns:foo"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			out := tokenName(tc.name, tc.sep)
			tester.AssertEqual(t, tc.out, out)
		})
	}
}

func TestRestoreNamespace(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		sep string
		key string
		out string
	}{
		"case01": {"", "", ""},
		"case02": {"", "foo", "foo"},
		"case03": {"", "ns:foo", "ns:foo"},
		"case04": {"", "ns_foo", "ns_foo"},
		"case05": {":", "", ""},
		"case06": {":", "foo", "foo"},
		"case07": {":", ":foo", ":foo"},
		"case08": {":", "ns:foo", "ns:foo"},
		"case09": {"_", "", ""},
		"case10": {"_", "foo", "foo"},
		"case11": {"_", "_foo", "_foo"},
		"case12": {"_", "ns_foo", "ns:foo"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			out := restoreNamespace(tc.sep, tc.key)
			tester.AssertEqual(t, tc.out, out)
		})
	}
}

func TestValueToToken(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		trim  bool
		value any
		token xml.Token
		err   error
	}{
		"case01": {false, nil, xml.CharData([]byte(nil)), nil},
		"case02": {false, "test", xml.CharData([]byte("test")), nil},
		"case03": {true, " test ", xml.CharData([]byte("test")), nil},
		"case04": {false, json.Number("123"), xml.CharData([]byte("123")), nil},
		"case05": {false, float64(1.2345), xml.CharData([]byte("1.2345")), nil},
		"case06": {false, true, xml.CharData([]byte("true")), nil},
		"case07": {false, false, xml.CharData([]byte("false")), nil},
		"case08": {false, 123, nil, &Error{Type: typeDataType}},
		"case09": {false, float64(1000000), xml.CharData([]byte("1000000")), nil},
		"case10": {false, float64(0.00001), xml.CharData([]byte("0.00001")), nil},
		"case11": {false, float64(0.0000001), xml.CharData([]byte("0.0000001")), nil},
		"case12": {false, float64(1e21), xml.CharData([]byte("1000000000000000000000")), nil},
		"case13": {false, float64(-1.5e-10), xml.CharData([]byte("-0.00000000015")), nil},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			token, err := valueToToken(tc.trim, tc.value)
			tester.AssertEqual(t, true, reflect.DeepEqual(tc.token, token))
			tester.AssertEqualErr(t, tc.err, err)
		})
	}
}
