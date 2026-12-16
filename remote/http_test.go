package remote

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func createTestClient(h http.HandlerFunc) (*client, *httptest.Server) {
	s := httptest.NewServer(h)
	c := &client{
		httpClient:  s.Client(),
		baseUrl:     s.URL,
		maxAttempts: 1,
		tokenId:     "testid",
		token:       "testtoken",
	}
	return c, s
}

func TestRequest(t *testing.T) {
	c, _ := createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/vnd.ravensrc.v1+json", r.Header.Get("Accept"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "Bearer testid.testtoken", r.Header.Get("Authorization"))
		assert.Equal(t, "/test", r.URL.Path)

		rw.WriteHeader(http.StatusOK)
	})
	r, err := c.requestOnce(context.Background(), "", "/test", nil)
	assert.NoError(t, err)
	assert.NotNil(t, r)
}

func TestSetCredentials(t *testing.T) {
	var authorization []string
	c, server := createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		authorization = append(authorization, r.Header.Get("Authorization"))
		rw.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	if _, err := c.requestOnce(context.Background(), http.MethodGet, "/test", nil); err != nil {
		t.Fatal(err)
	}
	c.SetCredentials("rotated-id", "rotated-token")
	if _, err := c.requestOnce(context.Background(), http.MethodGet, "/test", nil); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, []string{
		"Bearer testid.testtoken",
		"Bearer rotated-id.rotated-token",
	}, authorization)
}

func TestRequestRetry(t *testing.T) {
	// Test if the client attempts failed requests
	i := 0
	c, _ := createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		if i < 1 {
			rw.WriteHeader(http.StatusInternalServerError)
		} else {
			rw.WriteHeader(http.StatusOK)
		}
		i++
	})
	c.maxAttempts = 2
	r, err := c.request(context.Background(), "", "", nil)
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, http.StatusOK, r.StatusCode)
	assert.Equal(t, 2, i)

	// Test whether the client returns the last request after retry limit is reached
	i = 0
	c, _ = createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusInternalServerError)
		i++
	})
	c.maxAttempts = 2
	r, err = c.request(context.Background(), "get", "", nil)
	assert.Error(t, err)
	assert.Nil(t, r)

	v := AsRequestError(err)
	assert.NotNil(t, v)
	assert.Equal(t, http.StatusInternalServerError, v.StatusCode())
	assert.Equal(t, 3, i)
}

func TestGet(t *testing.T) {
	c, _ := createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Len(t, r.URL.Query(), 1)
		assert.Equal(t, "world", r.URL.Query().Get("hello"))
	})
	r, err := c.Get(context.Background(), "/test", q{"hello": "world"})
	assert.NoError(t, err)
	assert.NotNil(t, r)
}

func TestPost(t *testing.T) {
	test := map[string]string{
		"hello": "world",
	}
	c, _ := createTestClient(func(rw http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
	})
	r, err := c.Post(context.Background(), "/test", test)
	assert.NoError(t, err)
	assert.NotNil(t, r)
}

func TestTruncatedResponse(t *testing.T) {
	c, s := createTestClient(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		_, _ = io.WriteString(w, "{}")
	})
	defer s.Close()
	r, err := c.Get(t.Context(), "/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	_, err = r.Read()
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestReplayPost(t *testing.T) {
	var attempts atomic.Int32
	c, s := createTestClient(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, strings.Repeat("z", 1000), strings.Trim(string(data), "\""))
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	defer s.Close()
	r, err := c.Post(t.Context(), "/test", strings.Repeat("z", 1000))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	assert.Equal(t, int32(2), attempts.Load())
}

func TestServerPagination(t *testing.T) {
	c, s := createTestClient(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		assert.Equal(t, "1", r.URL.Query().Get("per_page"))
		_, _ = fmt.Fprintf(w, `{"data":[{"uuid":"%s"}],"meta":{"current_page":%s,"last_page":8}}`, page, page)
	})
	defer s.Close()
	servers, err := c.GetServers(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, server := range servers {
		ids = append(ids, server.Uuid)
	}
	assert.ElementsMatch(t, []string{"1", "2", "3", "4", "5", "6", "7", "8"}, ids)
}
