package xmljson

import (
	"encoding/xml"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestSimple_Decode(t *testing.T) {
	t.Parallel()
	base := Simple{
		TextKey:      "$",
		AttrPrefix:   "@",
		NamespaceSep: ":",
		emptyVal:     "",
	}
	t.Run("text key", func(t *testing.T) {
		s := base
		s.TextKey = "#text"
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice charlie="david">bob</alice>`)))
		want := map[string]any{"alice": map[string]any{"#text": "bob", "@charlie": "david"}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("attr prefix", func(t *testing.T) {
		s := base
		s.AttrPrefix = "%"
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice charlie="david">bob</alice>`)))
		want := map[string]any{"alice": map[string]any{"$": "bob", "%charlie": "david"}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("namespace sep", func(t *testing.T) {
		s := base
		s.NamespaceSep = "_**_"
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice foo:charlie="david">bob</alice>`)))
		want := map[string]any{"alice": map[string]any{"$": "bob", "@foo_**_charlie": "david"}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("trim space", func(t *testing.T) {
		s := base
		s.TrimSpace = true
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice charlie="david"> bob </alice>`)))
		want := map[string]any{"alice": map[string]any{"$": "bob", "@charlie": "david"}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("json value", func(t *testing.T) {
		s := base
		s.JSONValue = func(s string, se xml.StartElement) (any, error) { return "value", nil }
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice charlie="david">bob</alice>`)))
		want := map[string]any{"alice": map[string]any{"$": "value", "@charlie": "david"}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("json value error", func(t *testing.T) {
		s := base
		e := errors.New("parse error")
		s.JSONValue = func(s string, se xml.StartElement) (any, error) { return nil, e }
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice charlie="david">bob</alice>`)))
		tester.AssertEqualErr(t, e, err)
		tester.AssertEqual(t, true, reflect.DeepEqual(nil, d))
	})
	t.Run("inner json value error", func(t *testing.T) {
		s := base
		e := errors.New("parse error")
		s.JSONValue = func(s string, se xml.StartElement) (any, error) { return nil, e }
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice><bob>charlie</bob></alice>`)))
		tester.AssertEqualErr(t, e, err)
		tester.AssertEqual(t, true, reflect.DeepEqual(nil, d))
	})
	t.Run("end element mismatch", func(t *testing.T) {
		s := base
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice></bob>`)))
		tester.AssertEqualErr(t, &Error{Type: typeXMLDecode}, err)
		tester.AssertEqual(t, "go-xmljson/xmljson: xml decode: [element <alice> closed by </bob>]", err.Error())
		tester.AssertEqual(t, true, reflect.DeepEqual(nil, d))
	})
	t.Run("inner end element mismatch", func(t *testing.T) {
		s := base
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice><bob><charlie></david></bob></alice>`)))
		tester.AssertEqualErr(t, &Error{Type: typeXMLDecode}, err)
		tester.AssertEqual(t, "go-xmljson/xmljson: xml decode: [element <charlie> closed by </david>]", err.Error())
		tester.AssertEqual(t, true, reflect.DeepEqual(nil, d))
	})
	t.Run("end element namespace mismatch", func(t *testing.T) {
		s := base
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<foo:alice></bar:alice>`)))
		tester.AssertEqualErr(t, &Error{Type: typeXMLDecode}, err)
		tester.AssertEqual(t, "go-xmljson/xmljson: xml decode: [element <foo:alice> closed by </bar:alice>]", err.Error())
		tester.AssertEqual(t, true, reflect.DeepEqual(nil, d))
	})
}

func TestMergeChildren(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		target   map[string]any
		keys     []string
		children []any
		want     map[string]any
	}{
		"case01": {map[string]any{}, []string{}, []any{}, map[string]any{}},
		"case02": {map[string]any{}, []string{"a"}, []any{"A"}, map[string]any{"a": "A"}},
		"case03": {map[string]any{}, []string{"a", "b"}, []any{"A", "B"}, map[string]any{"a": "A", "b": "B"}},
		"case04": {map[string]any{}, []string{"a", "a"}, []any{"A", "AA"}, map[string]any{"a": []any{"A", "AA"}}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			mergeChildren(tc.target, tc.keys, tc.children)
			for k, v := range tc.want {
				tester.AssertEqual(t, true, reflect.DeepEqual(v, tc.target[k]))
			}
		})
	}
}

func TestSimple_WithEmptyValue(t *testing.T) {
	t.Parallel()
	base := Simple{
		TextKey:      "$",
		AttrPrefix:   "@",
		NamespaceSep: ":",
		emptyVal:     "",
	}
	t.Run("nil", func(t *testing.T) {
		s := base
		s.WithEmptyValue(EmptyValueNil)
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice></alice>`)))
		want := map[string]any{"alice": map[string]any{}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("string", func(t *testing.T) {
		s := base
		s.WithEmptyValue(EmptyValueString)
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice></alice>`)))
		want := map[string]any{"alice": map[string]any{"$": ""}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("map", func(t *testing.T) {
		s := base
		s.WithEmptyValue(EmptyValueMap)
		d, err := s.Decode(xml.NewDecoder(strings.NewReader(`<alice></alice>`)))
		want := map[string]any{"alice": map[string]any{"$": map[string]any{}}}
		tester.AssertEqual(t, true, reflect.DeepEqual(want, d))
		tester.AssertEqual(t, nil, err)
	})
	t.Run("panic", func(t *testing.T) {
		s := base
		defer func() {
			r := recover()
			tester.AssertEqualErr(t, &Error{Type: typeEmptyValue}, r.(error))
		}()
		s.WithEmptyValue(123)
	})
}
