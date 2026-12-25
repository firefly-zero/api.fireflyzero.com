package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/orsinium-labs/josh"
	"github.com/orsinium-labs/testo"
)

// Assert that the response body is equal to the expected JSON.
func (c *TestClient) EqBody(r *http.Response, exp string) any {
	c.is.Helper()
	var got any
	err := json.NewDecoder(r.Body).Decode(&got)
	c.is.NoErr(err)
	c.EqObject(got, exp)
	return got
}

// Assert that the given object (of any type) is equal to the expected JSON.
func (c *TestClient) EqObject(got any, exp string) {
	c.is.Helper()
	exp = strings.ReplaceAll(exp, "ANY", `any`)
	testo.Assert(c.t, got, exp)
}

// Ectract a Resource object from JSON:API response body.
func GetResource(body any) map[string]any {
	switch b := body.(type) {
	case map[string]any:
		if b["errors"] != nil {
			panic(fmt.Sprintf("error response: %v", b["errors"]))
		}
		if b["data"] == nil {
			panic(fmt.Sprintf("response has nil data: %v", b))
		}
		return b["data"].(map[string]any)
	case josh.Resp:
		if b.Errors != nil {
			panic(fmt.Sprintf("error response: %v", b.Errors))
		}
		if b.Data == nil {
			panic(fmt.Sprintf("response has nil data: %v", b))
		}
		return b.Data.(map[string]any)
	default:
		panic(fmt.Sprintf("invalid body type: %T", body))
	}
}

// Ectract list of Resource objects from JSON:API response body.
func GetResources(body any) []map[string]any {
	b := body.(map[string]any)
	if b["errors"] != nil {
		panic(fmt.Sprintf("error response: %v", b["errors"]))
	}
	if b["data"] == nil {
		panic(fmt.Sprintf("response has nil data: %v", b))
	}
	resources := b["data"].([]any)
	result := make([]map[string]any, 0, len(resources))
	for _, res := range resources {
		result = append(result, res.(map[string]any))
	}
	return result
}

func GetIDs(resources []map[string]any) []int32 {
	result := make([]int32, 0, len(resources))
	for _, resource := range resources {
		result = append(result, GetID(resource))
	}
	return result
}

// Get object ID from a raw resource object.
func GetID(resource map[string]any) int32 {
	strID := resource["id"].(string)
	return int32(josh.Must(strconv.ParseInt(strID, 10, 32)))
}

func GetAttr(resource map[string]any, path string) string {
	attrs := resource["attributes"].(map[string]any)
	return fmt.Sprintf("%v", attrs[path])
}
