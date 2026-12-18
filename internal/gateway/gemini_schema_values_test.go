package gateway

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Schema keywords describe schemas, not the JSON data held by their
// default, const, enum or examples values, which may use the same names
func TestGeminiSchemaLiteralValuesStayData(t *testing.T) {
	for _, key := range []string{"default", "const", "enum", "examples"} {
		t.Run(key, func(t *testing.T) {
			const value = `{"type":"STRING","example":"literal","nullable":true,"propertyOrdering":["type"],"nested":{"type":"OBJECT"}}`
			data := value
			if key == "enum" || key == "examples" {
				data = "[" + value + "]"
			}
			raw := []byte(`{"type":"OBJECT","properties":{"type":{"type":"STRING"}},"` + key + `":` + data + `}`)
			want := []byte(`{"type":"object","properties":{"type":{"type":"string"}},"` + key + `":` + data + `}`)
			var gotValue, wantValue any
			if err := json.Unmarshal(jsonSchema(raw), &gotValue); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(want, &wantValue); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(gotValue, wantValue) {
				t.Errorf("%s data was read as a schema: %s, want %s", key, jsonSchema(raw), want)
			}
		})
	}
}

// Gemini protobuf JSON serializes int64 schema constraints (maxItems, minItems,
// minLength, ...) as strings; jsonSchema turns those into JSON integers so
// strict OpenAI-compatible upstreams accept them (#9826), while leaving
// properties of the same name and literal data alone.
func TestGeminiSchemaInt64StringsBecomeIntegers(t *testing.T) {
	raw := []byte(`{
		"type": "OBJECT",
		"minProperties": "1",
		"maxProperties": "5",
		"properties": {
			"steps": {
				"type": "ARRAY",
				"minItems": "1",
				"maxItems": "12",
				"items": {
					"type": "STRING",
					"minLength": "1",
					"maxLength": "80"
				}
			},
			"maxItems": {
				"type": "STRING",
				"default": {"maxItems": "keep"}
			}
		}
	}`)
	want := []byte(`{
		"type": "object",
		"minProperties": 1,
		"maxProperties": 5,
		"properties": {
			"steps": {
				"type": "array",
				"minItems": 1,
				"maxItems": 12,
				"items": {
					"type": "string",
					"minLength": 1,
					"maxLength": 80
				}
			},
			"maxItems": {
				"type": "string",
				"default": {"maxItems": "keep"}
			}
		}
	}`)
	got := jsonSchema(raw)
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("got %s, want %s", got, want)
	}
}
