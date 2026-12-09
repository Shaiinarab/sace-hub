package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The htmx search box talks to this endpoint with `hx-get`, so the response must
// be an HTML fragment (not JSON) and the method contract must be enforced.
func TestSearchReturnsHTMLFragment(t *testing.T) {
	recorder := httptest.NewRecorder()
	Handler(recorder, httptest.NewRequest(http.MethodGet, "/api/search?q=robotics", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Errorf("Content-Type = %q, want text/html (htmx swaps this straight into the DOM)", contentType)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "روباتیک") {
		t.Errorf("expected the robotics path in the fragment")
	}
	if strings.Contains(body, "Bootcraft") {
		t.Errorf("unrelated paths must not match the query")
	}
	if strings.HasPrefix(strings.TrimSpace(body), "{") {
		t.Errorf("htmx expects markup, not JSON")
	}
}

func TestSearchEmptyQueryReturnsEveryPath(t *testing.T) {
	recorder := httptest.NewRecorder()
	Handler(recorder, httptest.NewRequest(http.MethodGet, "/api/search", nil))

	body := recorder.Body.String()
	for _, want := range []string{"کارگاه صفر", "مهندسی نرم‌افزار"} {
		if !strings.Contains(body, want) {
			t.Errorf("empty query should list every path; %q missing", want)
		}
	}
}

func TestSearchNoMatchHasAnEmptyState(t *testing.T) {
	recorder := httptest.NewRecorder()
	Handler(recorder, httptest.NewRequest(http.MethodGet, "/api/search?q=not-a-real-topic", nil))

	if body := recorder.Body.String(); !strings.Contains(body, "نتیجه‌ای پیدا نشد") {
		t.Errorf("expected a Persian empty state, got: %.120s", body)
	}
}

func TestSearchRejectsNonGet(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		Handler(recorder, httptest.NewRequest(method, "/api/search?q=ai", nil))
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s status = %d, want 405", method, recorder.Code)
		}
		if allow := recorder.Header().Get("Allow"); allow != http.MethodGet {
			t.Errorf("%s Allow header = %q, want GET", method, allow)
		}
	}
}

func TestSearchSetsSafeCachingAndSniffingHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	Handler(recorder, httptest.NewRequest(http.MethodGet, "/api/search?q=ai", nil))

	if cache := recorder.Header().Get("Cache-Control"); !strings.Contains(cache, "max-age") {
		t.Errorf("Cache-Control = %q, want a cacheable directive", cache)
	}
	if sniff := recorder.Header().Get("X-Content-Type-Options"); sniff != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", sniff)
	}
}
