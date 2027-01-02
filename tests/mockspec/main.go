// Command mockspec prepares the Bitbucket Swagger document for Stoplight Prism.
//
// It reads the document from the URL or file given as its argument and writes
// the adjusted document to stdout. See prepare for the adjustments.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

const definitionPrefix = "#/definitions/"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: mockspec <url or file>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mockspec:", err)
		os.Exit(1)
	}
}

func run(source string, out io.Writer) error {
	in, err := open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	var doc map[string]interface{}
	if err := json.NewDecoder(in).Decode(&doc); err != nil {
		return fmt.Errorf("decode %s: %w", source, err)
	}
	if err := prepare(doc); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(doc)
}

func open(source string) (io.ReadCloser, error) {
	if !strings.HasPrefix(source, "http://") && !strings.HasPrefix(source, "https://") {
		return os.Open(source)
	}
	client := &http.Client{Timeout: time.Minute}
	res, err := client.Get(source)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("get %s: %s", source, res.Status)
	}
	return res.Body, nil
}

// prepare adjusts doc in place:
//
//   - Circular references become plain objects. Prism 3 answers 500 for every
//     response schema that contains one, such as repository.parent.
//   - "type" is no longer required. The schemas require it in request bodies
//     too, but Bitbucket's own request examples leave it out.
//   - Pages lose their "next" link. Prism fills it with http://example.com,
//     which auto-paging would then follow.
func prepare(doc map[string]interface{}) error {
	definitions, ok := doc["definitions"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("the document has no definitions")
	}

	done := map[string]bool{}
	// Sorted, so that the same document always loses the same references.
	for _, name := range slices.Sorted(maps.Keys(definitions)) {
		breakCycles(definitions, map[string]interface{}{"$ref": definitionPrefix + name}, map[string]bool{}, done)
	}

	if object, ok := definitions["object"].(map[string]interface{}); ok {
		delete(object, "required")
	}

	dropNextLinks(doc)
	return nil
}

func breakCycles(definitions map[string]interface{}, node interface{}, active, done map[string]bool) {
	switch n := node.(type) {
	case map[string]interface{}:
		if ref, ok := n["$ref"].(string); ok && strings.HasPrefix(ref, definitionPrefix) {
			name := strings.TrimPrefix(ref, definitionPrefix)
			if active[name] {
				delete(n, "$ref")
				n["type"] = "object"
				return
			}
			if !done[name] {
				active[name] = true
				breakCycles(definitions, definitions[name], active, done)
				delete(active, name)
				done[name] = true
			}
			return
		}
		for _, key := range slices.Sorted(maps.Keys(n)) {
			breakCycles(definitions, n[key], active, done)
		}
	case []interface{}:
		for _, child := range n {
			breakCycles(definitions, child, active, done)
		}
	}
}

func dropNextLinks(node interface{}) {
	switch n := node.(type) {
	case map[string]interface{}:
		if properties, ok := n["properties"].(map[string]interface{}); ok && properties["values"] != nil {
			delete(properties, "next")
		}
		for _, child := range n {
			dropNextLinks(child)
		}
	case []interface{}:
		for _, child := range n {
			dropNextLinks(child)
		}
	}
}
