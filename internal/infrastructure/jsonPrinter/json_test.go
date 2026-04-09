package jsonPrinter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

func TestJsonResult_PrintResult(t *testing.T) {
	result := &analizator.LogsResult{
		Files:               []string{"access.log", "error.log"},
		CountResponses:      100,
		AverageResponses:    512.75,
		MaxResponses:        2048.0,
		PercentileResponses: 1800.50,
		CodeFrequency: []analizator.CodeResponsesInfo{
			{Code: 200, Count: 80},
			{Code: 404, Count: 15},
			{Code: 500, Count: 5},
		},
		Recourses: []analizator.RecoursesInfo{
			{Resource: "/api/users", Count: 45},
			{Resource: "/api/posts", Count: 30},
			{Resource: "/home", Count: 25},
		},
		Date: []analizator.DateInfo{
			{Date: "2025-01-15", Weekday: "Wednesday", Count: 50, Percent: 50.0},
			{Date: "2025-01-16", Weekday: "Thursday", Count: 30, Percent: 30.0},
			{Date: "2025-01-17", Weekday: "Friday", Count: 20, Percent: 20.0},
		},
		UnicualProtocols: []string{"HTTP/1.1", "HTTP/2.0"},
	}

	printer := &JsonResult{}

	jsonData, err := printer.PrintResult(result)

	assert.NoError(t, err)
	assert.NotNil(t, jsonData)

	var parsedResult map[string]interface{}
	err = json.Unmarshal(jsonData, &parsedResult)
	assert.NoError(t, err)

	assert.Equal(t, []interface{}{"access.log", "error.log"}, parsedResult["files"])
	assert.Equal(t, float64(100), parsedResult["totalRequestsCount"])

	responseSizeMap := parsedResult["responseSizeInBytes"].(map[string]interface{})
	assert.Equal(t, 512.75, responseSizeMap["average"])
	assert.Equal(t, 2048.0, responseSizeMap["max"])
	assert.Equal(t, 1800.50, responseSizeMap["p95"])

	resources := parsedResult["resources"].([]interface{})
	assert.Len(t, resources, 3)
	firstResource := resources[0].(map[string]interface{})
	assert.Equal(t, "/api/users", firstResource["resource"])
	assert.Equal(t, float64(45), firstResource["totalRequestsCount"])

	responseCodes := parsedResult["responseCodes"].([]interface{})
	assert.Len(t, responseCodes, 3)
	firstCode := responseCodes[0].(map[string]interface{})
	assert.Equal(t, float64(200), firstCode["code"])
	assert.Equal(t, float64(80), firstCode["totalResponsesCount"])

	requestsPerDate := parsedResult["requestsPerDate"].([]interface{})
	assert.Len(t, requestsPerDate, 3)
	firstDate := requestsPerDate[0].(map[string]interface{})
	assert.Equal(t, "2025-01-15", firstDate["date"])
	assert.Equal(t, "Wednesday", firstDate["weekday"])
	assert.Equal(t, float64(50), firstDate["totalRequestsCount"])
	assert.Equal(t, 50.0, firstDate["totalRequestsPercentage"])

	protocols := parsedResult["uniqueProtocols"].([]interface{})
	assert.Equal(t, []interface{}{"HTTP/1.1", "HTTP/2.0"}, protocols)
}

func TestJsonResult_PrintResult_EmptyData(t *testing.T) {

	result := &analizator.LogsResult{
		Files:               []string{},
		CountResponses:      0,
		AverageResponses:    0.0,
		MaxResponses:        0.0,
		PercentileResponses: 0.0,
		CodeFrequency:       []analizator.CodeResponsesInfo{},
		Recourses:           []analizator.RecoursesInfo{},
		Date:                []analizator.DateInfo{},
		UnicualProtocols:    []string{},
	}

	printer := &JsonResult{}

	jsonData, err := printer.PrintResult(result)

	assert.NoError(t, err)
	assert.NotNil(t, jsonData)

	var parsedResult map[string]interface{}
	err = json.Unmarshal(jsonData, &parsedResult)
	assert.NoError(t, err)

	if files, exists := parsedResult["files"]; exists && files != nil {
		assert.Equal(t, []interface{}{}, files)
	}
	assert.Equal(t, float64(0), parsedResult["totalRequestsCount"])

	responseSizeMap := parsedResult["responseSizeInBytes"].(map[string]interface{})
	assert.Equal(t, 0.0, responseSizeMap["average"])
	assert.Equal(t, 0.0, responseSizeMap["max"])
	assert.Equal(t, 0.0, responseSizeMap["p95"])

	if resources, exists := parsedResult["resources"]; exists && resources != nil {
		assert.Equal(t, []interface{}{}, resources)
	}
	if codes, exists := parsedResult["responseCodes"]; exists && codes != nil {
		assert.Equal(t, []interface{}{}, codes)
	}
	if dates, exists := parsedResult["requestsPerDate"]; exists && dates != nil {
		assert.Equal(t, []interface{}{}, dates)
	}
	assert.Equal(t, []interface{}{}, parsedResult["uniqueProtocols"])
}

func TestJsonResult_PrintResult_SingleEntry(t *testing.T) {
	result := &analizator.LogsResult{
		Files:               []string{"single.log"},
		CountResponses:      1,
		AverageResponses:    1024.0,
		MaxResponses:        1024.0,
		PercentileResponses: 1024.0,
		CodeFrequency: []analizator.CodeResponsesInfo{
			{Code: 200, Count: 1},
		},
		Recourses: []analizator.RecoursesInfo{
			{Resource: "/test", Count: 1},
		},
		Date: []analizator.DateInfo{
			{Date: "2025-01-15", Weekday: "Wednesday", Count: 1, Percent: 100.0},
		},
		UnicualProtocols: []string{"HTTP/1.1"},
	}

	printer := &JsonResult{}

	jsonData, err := printer.PrintResult(result)

	assert.NoError(t, err)
	assert.NotNil(t, jsonData)

	var parsedResult map[string]interface{}
	err = json.Unmarshal(jsonData, &parsedResult)
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"single.log"}, parsedResult["files"])
	assert.Equal(t, float64(1), parsedResult["totalRequestsCount"])

	resources := parsedResult["resources"].([]interface{})
	assert.Len(t, resources, 1)

	responseCodes := parsedResult["responseCodes"].([]interface{})
	assert.Len(t, responseCodes, 1)

	requestsPerDate := parsedResult["requestsPerDate"].([]interface{})
	assert.Len(t, requestsPerDate, 1)

	protocols := parsedResult["uniqueProtocols"].([]interface{})
	assert.Equal(t, []interface{}{"HTTP/1.1"}, protocols)
}

func TestJsonResult_ValidJSONSchema(t *testing.T) {

	result := &analizator.LogsResult{
		Files:               []string{"access.log"},
		CountResponses:      50,
		AverageResponses:    750.5,
		MaxResponses:        1500.0,
		PercentileResponses: 1425.0,
		CodeFrequency: []analizator.CodeResponsesInfo{
			{Code: 200, Count: 40},
			{Code: 404, Count: 8},
			{Code: 500, Count: 2},
		},
		Recourses: []analizator.RecoursesInfo{
			{Resource: "/", Count: 20},
			{Resource: "/api/data", Count: 15},
			{Resource: "/images/logo.png", Count: 15},
		},
		Date: []analizator.DateInfo{
			{Date: "2025-01-15", Weekday: "Wednesday", Count: 25, Percent: 50.0},
			{Date: "2025-01-16", Weekday: "Thursday", Count: 25, Percent: 50.0},
		},
		UnicualProtocols: []string{"HTTP/1.1", "HTTP/2.0"},
	}

	printer := &JsonResult{}
	jsonData, err := printer.PrintResult(result)

	assert.NoError(t, err)

	var schema map[string]interface{}
	err = json.Unmarshal(jsonData, &schema)
	assert.NoError(t, err)

	requiredFields := []string{"files", "totalRequestsCount", "responseSizeInBytes", "resources", "responseCodes"}
	for _, field := range requiredFields {
		assert.Contains(t, schema, field, "Missing required field: %s", field)
	}

	assert.IsType(t, []interface{}{}, schema["files"])
	assert.IsType(t, float64(0), schema["totalRequestsCount"])
	assert.IsType(t, map[string]interface{}{}, schema["responseSizeInBytes"])
	assert.IsType(t, []interface{}{}, schema["resources"])
	assert.IsType(t, []interface{}{}, schema["responseCodes"])
}

func TestJsonResult_NilResult(t *testing.T) {
	printer := &JsonResult{}

	assert.Panics(t, func() {
		_, _ = printer.PrintResult(nil)
	})
}
