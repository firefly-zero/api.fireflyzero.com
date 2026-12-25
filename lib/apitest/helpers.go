package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/go-cmp/cmp"
	"github.com/matryer/is"
	"github.com/orsinium-labs/josh"
)

// Assert that the response body is equal to the expected JSON.
func EqBody(is *is.I, r *http.Response, exp string) any {
	is.Helper()
	var got any
	err := json.NewDecoder(r.Body).Decode(&got)
	is.NoErr(err)
	EqObject(is, got, exp)
	return got
}

// Assert that the given object (of any type) is equal to the expected JSON.
func EqObject(is *is.I, got any, exp string) {
	is.Helper()
	var want any
	exp = strings.ReplaceAll(exp, "ANY", `"ANY"`)
	err := json.Unmarshal([]byte(exp), &want)
	is.NoErr(err)

	diff := cmp.Diff(
		want, got,
		// If the expected value is -1, allow any actual value.
		// It is used to discard IDs and dates from the input.
		cmp.FilterValues(func(a, b any) bool {
			return a == "ANY" || b == "ANY"
		}, cmp.Ignore()),
	)
	if diff != "" {
		fmt.Println(diff)
		is.Fail()
	}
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
