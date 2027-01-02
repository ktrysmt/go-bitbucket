package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrepare(t *testing.T) {
	t.Parallel()
	var doc map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(`{
		"definitions": {
			"object": {"type": "object", "properties": {"type": {"type": "string"}}, "required": ["type"]},
			"repository": {"allOf": [{"$ref": "#/definitions/object"}, {"properties": {
				"parent": {"$ref": "#/definitions/repository"},
				"project": {"$ref": "#/definitions/project"}
			}}]},
			"project": {"properties": {"name": {"type": "string"}}},
			"page": {"properties": {
				"next": {"type": "string"},
				"values": {"items": {"$ref": "#/definitions/repository"}}
			}},
			"step": {"properties": {"next": {"type": "string"}}}
		}
	}`), &doc))

	require.NoError(t, prepare(doc))

	got, err := json.Marshal(doc)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"definitions": {
			"object": {"type": "object", "properties": {"type": {"type": "string"}}},
			"repository": {"allOf": [{"$ref": "#/definitions/object"}, {"properties": {
				"parent": {"type": "object"},
				"project": {"$ref": "#/definitions/project"}
			}}]},
			"project": {"properties": {"name": {"type": "string"}}},
			"page": {"properties": {
				"values": {"items": {"$ref": "#/definitions/repository"}}
			}},
			"step": {"properties": {"next": {"type": "string"}}}
		}
	}`, string(got))
}

func TestPrepare_NoDefinitions(t *testing.T) {
	t.Parallel()
	assert.Error(t, prepare(map[string]interface{}{}))
}
