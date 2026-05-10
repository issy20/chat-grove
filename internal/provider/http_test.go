package provider

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compile-time: *http.Client must satisfy HTTPDoer
var _ HTTPDoer = (*http.Client)(nil)

func TestNewHTTPClient_TimeoutIs60s(t *testing.T) {
	c := NewHTTPClient()
	assert.Equal(t, 60*time.Second, c.Timeout)
}

func TestNewHTTPClient_DisablesRedirect(t *testing.T) {
	c := NewHTTPClient()
	require.NotNil(t, c.CheckRedirect)
	// CheckRedirect は ErrUseLastResponse を返してリダイレクト追跡を停止させる
	err := c.CheckRedirect(nil, nil)
	assert.True(t, errors.Is(err, http.ErrUseLastResponse))
}

func TestNewHTTPClient_RoundTripsViaHTTPTest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := NewHTTPClient()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	resp, err := c.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "ok", string(body))
}

func TestNewHTTPClient_DoesNotFollowRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	}))
	defer srv.Close()

	c := NewHTTPClient()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	resp, err := c.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	// CheckRedirect が ErrUseLastResponse を返すと、初回 302 がそのまま返る
	assert.Equal(t, http.StatusFound, resp.StatusCode)
}
