package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeStore ใช้แทนฐานข้อมูลจริงตอน test จึงรัน test ได้โดยไม่ต้องมี PostgreSQL
type fakeStore struct{ items []Item }

func (f *fakeStore) ListItems(ctx context.Context) ([]Item, error) { return f.items, nil }
func (f *fakeStore) AddItem(ctx context.Context, name string) (Item, error) {
	it := Item{ID: int64(len(f.items) + 1), Name: name}
	f.items = append(f.items, it)
	return it, nil
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"apple", "apple", false},
		{"  มะม่วง  ", "มะม่วง", false},
		{"", "", true},
		{"   ", "", true},
		{strings.Repeat("ก", 100), strings.Repeat("ก", 100), false},
		{strings.Repeat("ก", 101), "", true},
	}
	for _, tc := range tests {
		got, err := ValidateName(tc.in)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("ValidateName(%q) = %q, %v; want %q, error=%v", tc.in, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(&fakeStore{}).ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestAddAndListItems(t *testing.T) {
	srv := NewServer(&fakeStore{})

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/api/items", strings.NewReader(`{"name":"test"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST: got %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/items", nil))
	if !strings.Contains(rec.Body.String(), `"name":"test"`) {
		t.Fatalf("GET: got %s", rec.Body.String())
	}
}

func TestAddItemRejectsEmptyName(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(&fakeStore{}).ServeHTTP(rec, httptest.NewRequest("POST", "/api/items", strings.NewReader(`{"name":"  "}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}
