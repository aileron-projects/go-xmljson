package xmljson_test

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"testing"

	"github.com/aileron-projects/go-xmljson"
)

var (
	xmlFile  = "00_wiki.xml"
	jsonFile = "00_wiki.json"
)

func BenchmarkSimple_XMLtoJSON(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewSimple(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/xml/" + xmlFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.XMLtoJSON(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSimple_JSONtoXML(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewSimple(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/simple/" + jsonFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.JSONtoXML(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRayFish_XMLtoJSON(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewRayFish(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/xml/" + xmlFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.XMLtoJSON(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRayFish_JSONtoXML(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewRayFish(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/rayfish/" + jsonFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.JSONtoXML(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBadgerFish_XMLtoJSON(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewBadgerFish(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/xml/" + xmlFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.XMLtoJSON(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBadgerFish_JSONtoXML(b *testing.B) {
	c := xmljson.Converter{
		EncodeDecoder: xmljson.NewBadgerFish(),
		Header:        xml.Header,
	}
	c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
	c.WithJSONEncoderOpts(func(e *json.Encoder) { e.SetEscapeHTML(false) })

	data, err := os.ReadFile("./testdata/badgerfish/" + jsonFile)
	if err != nil {
		panic(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := c.JSONtoXML(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}
