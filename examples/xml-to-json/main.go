package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/aileron-projects/go-xmljson"
)

var (
	file = flag.String("file", "input.xml", "xml file path")
	typ  = flag.String("type", "simple", "conversion type (0|simple, 1|badgerfish, 2|rayfish)")
)

func main() {
	flag.Parse()
	if *file == "" {
		flag.Usage()
		os.Exit(1)
	}
	xmlData, err := os.ReadFile(*file)
	if err != nil {
		panic(err)
	}

	var c xmljson.Converter
	switch strings.ToLower(*typ) {
	case "0", "simple":
		c = xmljson.Converter{EncodeDecoder: xmljson.NewSimple()}
	case "1", "badgerfish":
		c = xmljson.Converter{EncodeDecoder: xmljson.NewBadgerFish()}
	case "2", "rayfish":
		c = xmljson.Converter{EncodeDecoder: xmljson.NewRayFish()}
	default:
		fmt.Println("unsupported type: `" + *typ + "`")
		flag.Usage()
		os.Exit(1)
	}
	c.WithJSONEncoderOpts(
		func(e *json.Encoder) {
			e.SetEscapeHTML(false)
			e.SetIndent("", "  ")
		},
	)
	jsonData, err := c.XMLtoJSON(xmlData)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(jsonData))
}
