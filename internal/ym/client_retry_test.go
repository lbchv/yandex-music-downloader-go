package ym

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testClient(serverURL string, maxTries int) *Client {
	return NewClient("token", Options{
		BaseURL:    serverURL,
		MaxTries:   maxTries,
		RetryDelay: 0,
		Timeout:    time.Second,
	})
}

func TestRetryOnServerError(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error":{"message":"boom"}}`)
			return
		}
		fmt.Fprint(w, `{"result":[{"id":1,"name":"A"}]}`)
	}))
	defer server.Close()

	artists, err := testClient(server.URL, 2).Artists(context.Background(), []string{"1"})
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Fatalf("hits = %d, want 3", hits)
	}
	if len(artists) != 1 || artists[0].Name == nil || *artists[0].Name != "A" {
		t.Fatalf("unexpected artists: %+v", artists)
	}
}

func TestNoRetryOnUnauthorized(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"Unauthorized"}}`)
	}))
	defer server.Close()

	_, err := testClient(server.URL, 5).Artists(context.Background(), []string{"1"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
	if !IsUnauthorized(err) {
		t.Fatalf("expected an unauthorized error, got %v", err)
	}
}

func TestRetriesOnNotFound(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"message":"not found"}}`)
	}))
	defer server.Close()

	_, err := testClient(server.URL, 1).Artists(context.Background(), []string{"1"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if hits != 2 {
		t.Fatalf("hits = %d, want 2 (initial + one retry)", hits)
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected a 404 HTTPError, got %v", err)
	}
	if httpErr.Message != "not found" {
		t.Fatalf("message = %q, want %q", httpErr.Message, "not found")
	}
}

func TestZeroTriesMeansInfiniteRetries(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 4 {
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprint(w, `{"error":{"message":"bad gateway"}}`)
			return
		}
		fmt.Fprint(w, `{"result":[]}`)
	}))
	defer server.Close()

	if _, err := testClient(server.URL, 0).Artists(context.Background(), []string{"1"}); err != nil {
		t.Fatal(err)
	}
	if hits != 4 {
		t.Fatalf("hits = %d, want 4", hits)
	}
}

func TestPostBodyIsResentOnRetry(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		if got := r.Form["artist-ids"]; len(got) != 1 || got[0] != "7" {
			t.Errorf("artist-ids = %v", got)
		}
		fmt.Fprint(w, `{"result":[]}`)
	}))
	defer server.Close()

	if _, err := testClient(server.URL, 1).Artists(context.Background(), []string{"7"}); err != nil {
		t.Fatal(err)
	}
	if hits != 2 {
		t.Fatalf("hits = %d, want 2", hits)
	}
}

func TestRetriesOnBodyReadError(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("short"))
			return
		}
		fmt.Fprint(w, `{"result":[]}`)
	}))
	defer server.Close()

	if _, err := testClient(server.URL, 1).Artists(context.Background(), []string{"1"}); err != nil {
		t.Fatal(err)
	}
	if hits != 2 {
		t.Fatalf("hits = %d, want 2", hits)
	}
}
