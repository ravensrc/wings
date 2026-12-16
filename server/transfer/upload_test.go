package transfer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUploadArchive(t *testing.T) {
	const payload = "server archive"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "test-token" {
			t.Error("missing transfer token")
		}
		file, _, err := r.FormFile("archive")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || string(data) != payload || r.FormValue("checksum") != fmt.Sprintf("%x", sha256.Sum256(data)) {
			t.Error("invalid multipart data")
		}
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	result, err := uploadArchive(ctx, srv.URL, "test-token", func(_ context.Context, w io.Writer) error { _, err := io.WriteString(w, payload); return err }, func() {})
	if err != nil || string(result) != "ok" {
		t.Fatalf("response %q: %v", result, err)
	}
}
func TestUploadSourceFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	failure := errors.New("archive failed")
	_, err := uploadArchive(ctx, srv.URL, "", func(context.Context, io.Writer) error { return failure }, func() {})
	if !errors.Is(err, failure) {
		t.Fatalf("expected source error, got %v", err)
	}
}
func TestUploadRejectionStopsWriter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.CopyN(io.Discard, r.Body, 1)
		w.Header().Set("Connection", "close")
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	stopped := make(chan struct{})
	_, err := uploadArchive(ctx, srv.URL, "", func(ctx context.Context, w io.Writer) error {
		defer close(stopped)
		block := make([]byte, 32768)
		for ctx.Err() == nil {
			if _, err := w.Write(block); err != nil {
				return err
			}
		}
		return ctx.Err()
	}, func() {})
	if err == nil {
		t.Fatal("expected rejection")
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("producer still blocked")
	}
}
