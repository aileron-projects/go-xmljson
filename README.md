<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-xmljson?sort=semver)](https://github.com/aileron-projects/go-xmljson/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-xmljson.svg)](https://pkg.go.dev/github.com/aileron-projects/go-xmljson)
[![Test](https://github.com/aileron-projects/go-xmljson/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-xmljson/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-xmljson)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-xmljson)

</div>

# go-xmljson

**XML and JSON conversion library for Go.**

## Features

- Bidirectional conversion: XML to JSON and JSON to XML.
- Multiple conventions: **Simple**, **BadgerFish** and **RayFish**.
- Customizable keys, attribute prefix, namespace separator and value conversion.
- Suitable for SOAP/REST transformation.
- Fast, and no dependencies other than the standard library.

## Installation

```sh
go get github.com/aileron-projects/go-xmljson
```

## Quick Start

```go
package main

import (
  "fmt"

  "github.com/aileron-projects/go-xmljson"
)

func main() {
  c := xmljson.Converter{
    EncodeDecoder: xmljson.NewSimple(), // or NewBadgerFish(), NewRayFish()
  }

  // XML to JSON
  j, err := c.XMLtoJSON([]byte(`<alice charlie="david">bob</alice>`))
  if err != nil {
    panic(err)
  }
  fmt.Println(string(j)) // {"alice":{"$":"bob","@charlie":"david"}}

  // JSON to XML
  x, err := c.JSONtoXML(j)
  if err != nil {
    panic(err)
  }
  fmt.Println(string(x)) // <alice charlie="david">bob</alice>
}
```

## Conventions

The same XML is converted differently depending on the convention.
All conventions convert back to the original XML.

```xml
<user id="1"><name>alice</name><tag>a</tag><tag>b</tag></user>
```

| Convention   | Constructor           | Characteristics                                    |
| ------------ | --------------------- | -------------------------------------------------- |
| Simple       | `NewSimple()`         | Most compact. Text-only elements become values.    |
| BadgerFish   | `NewBadgerFish()`     | Text is always stored under `$`.                   |
| RayFish      | `NewRayFish()`        | Uniform `#name`/`#text`/`#children` structure.     |

<details>
<summary>Simple</summary>

```json
{ "user": { "@id": "1", "name": "alice", "tag": ["a", "b"] } }
```

</details>

<details>
<summary>BadgerFish</summary>

```json
{ "user": { "@id": "1", "name": { "$": "alice" }, "tag": [{ "$": "a" }, { "$": "b" }] } }
```

</details>

<details>
<summary>RayFish</summary>

```json
{
  "#name": "user",
  "#text": "",
  "#children": [
    { "#name": "@id", "#text": "1", "#children": [] },
    { "#name": "name", "#text": "alice", "#children": [] },
    { "#name": "tag", "#text": "a", "#children": [] },
    { "#name": "tag", "#text": "b", "#children": [] }
  ]
}
```

</details>

Detailed conversion rules are documented in the GoDoc of
[Simple](https://pkg.go.dev/github.com/aileron-projects/go-xmljson#Simple),
[BadgerFish](https://pkg.go.dev/github.com/aileron-projects/go-xmljson#BadgerFish) and
[RayFish](https://pkg.go.dev/github.com/aileron-projects/go-xmljson#RayFish).

## Customization

Each convention is a struct whose fields can be configured directly
(e.g. `TextKey`, `AttrPrefix`, `NamespaceSep`, `TrimSpace`, `XMLValue`, `JSONValue`).
Encoders and decoders of `encoding/xml` and `encoding/json` can also be tuned.

```go
c := xmljson.Converter{
  EncodeDecoder: &xmljson.BadgerFish{
    TextKey:      "#text",
    AttrPrefix:   "-",
    NamespaceSep: ":",
    TrimSpace:    true,
  },
  Header: xml.Header, // Prepend <?xml ...?> to the XML output.
}
c.WithXMLEncoderOpts(func(e *xml.Encoder) { e.Indent("", "  ") })
c.WithJSONDecoderOpts(func(d *json.Decoder) { d.UseNumber() })
```

See [example_test.go](./example_test.go) for more, including non UTF-8 XML input.

## Examples

- [examples/xml-to-json/](./examples/xml-to-json/)
- [examples/json-to-xml/](./examples/json-to-xml/)

## Benchmarks

Measured with [testdata/xml/00_wiki.xml](./testdata/xml/00_wiki.xml) and the corresponding JSON.
Run `go test -bench . -benchmem` to reproduce (see [benchmark_test.go](./benchmark_test.go)).

```txt
BenchmarkSimple_XMLtoJSON-8        8808   170946 ns/op   45126 B/op    711 allocs/op
BenchmarkSimple_JSONtoXML-8        5277   200499 ns/op   51323 B/op    641 allocs/op
BenchmarkRayFish_XMLtoJSON-8       7983   305133 ns/op   60770 B/op   1470 allocs/op
BenchmarkRayFish_JSONtoXML-8       5449   224865 ns/op   92628 B/op   1096 allocs/op
BenchmarkBadgerFish_XMLtoJSON-8    9214   132736 ns/op   56156 B/op    814 allocs/op
BenchmarkBadgerFish_JSONtoXML-8   10000   114447 ns/op   51803 B/op    650 allocs/op
```

## References

- [JSON and XML Conversion](https://wiki.open311.org/JSON_and_XML_Conversion/)
- [BadgerFish](http://www.sklar.com/badgerfish/)
- [xmljson - pypi.org](https://pypi.org/project/xmljson/)
