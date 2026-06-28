package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponses(t *testing.T) {
	ok := OK(map[string]string{"id": "1"}, "loaded")
	if !ok.Success || ok.Message != "loaded" || ok.Error != nil {
		t.Fatalf("unexpected ok response: %#v", ok)
	}

	status, fail := Fail[any]("NOT_FOUND", "missing", http.StatusNotFound, map[string]any{"id": 1})
	if status != http.StatusNotFound || fail.Success || fail.Error.Code != "NOT_FOUND" {
		t.Fatalf("unexpected fail response: %d %#v", status, fail)
	}
}

func TestHTTPResponseHelpers(t *testing.T) {
	recorder := httptest.NewRecorder()
	Success(recorder, http.StatusCreated, "created", map[string]string{"id": "1"})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body Body
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "created" {
		t.Fatalf("body = %#v", body)
	}
}
