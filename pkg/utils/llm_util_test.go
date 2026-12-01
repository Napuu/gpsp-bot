package utils

import (
	"encoding/json"
	"testing"
)

func TestResponseUnmarshalStringContent(t *testing.T) {
	body := `{
		"id": "abc",
		"choices": [{
			"index": 0,
			"message": {"role": "assistant", "content": "mikko ei mene töihin"}
		}]
	}`

	var response Response
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("string content should unmarshal: %v", err)
	}
	if got := response.Choices[0].Message.Content; got != "mikko ei mene töihin" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestResponseUnmarshalContentPartsArray(t *testing.T) {
	body := `{
		"id": "abc",
		"choices": [{
			"index": 0,
			"message": {
				"role": "assistant",
				"content": [
					{"type": "text", "text": "mikko "},
					{"type": "text", "text": "ei mene töihin"}
				]
			}
		}]
	}`

	var response Response
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("array content should unmarshal: %v", err)
	}
	if got := response.Choices[0].Message.Content; got != "mikko ei mene töihin" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestResponseUnmarshalNullContent(t *testing.T) {
	body := `{
		"id": "abc",
		"choices": [{
			"index": 0,
			"message": {"role": "assistant", "content": null}
		}]
	}`

	var response Response
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("null content should unmarshal: %v", err)
	}
	if got := response.Choices[0].Message.Content; got != "" {
		t.Fatalf("expected empty content, got %q", got)
	}
}
