package alicercelabs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetriesIdempotentRequestOn503(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.Header().Set("Retry-After", "0")
			errorJSON(http.StatusServiceUnavailable, "indisponível")(w, r)
			return
		}
		envelopeJSON(t, map[string]any{"ip": "8.8.8.8"})(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.IP.Lookup(context.Background(), "8.8.8.8", nil)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if result.IP != "8.8.8.8" || calls.Load() != 3 {
		t.Errorf("got ip=%q after %d calls, want 3", result.IP, calls.Load())
	}
}

func TestRetryResendsRequestBody(t *testing.T) {
	var calls atomic.Int32
	var bodies []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		mu.Unlock()
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			errorJSON(http.StatusBadGateway, "gateway")(w, r)
			return
		}
		envelopeJSON(t, map[string]any{})(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.KV.Put(context.Background(), "k", "v", 0); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if len(bodies) != 2 || bodies[0] != bodies[1] || !strings.Contains(bodies[1], `"value":"v"`) {
		t.Errorf("got bodies %q", bodies)
	}
}

func TestRetriesBadGatewayWithBackoff(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		envelopeJSON(t, map[string]any{"ip": "8.8.8.8"})(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	if _, err := c.IP.Self(context.Background(), nil); err != nil || calls.Load() != 2 {
		t.Errorf("got err=%v after %d calls, want success after 2", err, calls.Load())
	}
}

func TestNoRetryOn503WithoutRetryAfter(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		errorJSON(http.StatusServiceUnavailable, "endereço não encontrado")(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	_, err := c.Maps.Geocode(context.Background(), "lugar nenhum")
	if !IsServiceUnavailable(err) || calls.Load() != 1 {
		t.Errorf("got err=%v after %d calls, want one 503", err, calls.Load())
	}
}

func TestNoRetryOnPost(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		errorJSON(http.StatusServiceUnavailable, "indisponível")(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	err := c.Queue.Push(context.Background(), "fila", "msg")
	if !IsServiceUnavailable(err) || calls.Load() != 1 {
		t.Errorf("got err=%v after %d calls, want one 503", err, calls.Load())
	}
}

func TestLongRetryAfterIsReturnedNotWaited(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "30")
		errorJSON(http.StatusServiceUnavailable, "limite de requisições indisponível")(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	start := time.Now()
	_, err := c.EdgeDB.List(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 || apiErr.RetryAfter != 30 {
		t.Fatalf("got %v, want 503 with RetryAfter=30", err)
	}
	if calls.Load() != 1 || time.Since(start) > 2*time.Second {
		t.Errorf("waited %v over %d calls, want an immediate error", time.Since(start), calls.Load())
	}
}

func TestRetryStopsAfterMaxRetries(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"success":false,"error":"limite"}`))
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL), WithMaxRetries(1))
	_, err := c.KV.Get(context.Background(), "k")
	if !IsRateLimit(err) || calls.Load() != 2 {
		t.Errorf("got err=%v after %d calls, want 429 after 2", err, calls.Load())
	}
}

func TestRetryWaitHonorsContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3")
		errorJSON(http.StatusServiceUnavailable, "indisponível")(w, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	c := New("tok", WithAPIBase(srv.URL))
	_, err := c.KV.Get(ctx, "k")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want context.DeadlineExceeded", err)
	}
}

func TestConnectionErrorIsTypedAndRetried(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	base := srv.URL
	srv.Close()

	c := New("tok", WithAPIBase(base), WithMaxRetryWait(time.Second))
	_, err := c.KV.Get(context.Background(), "k")
	var connErr *ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("got %T %v, want *ConnectionError", err, err)
	}
	if connErr.Timeout() || connErr.Unwrap() == nil {
		t.Errorf("got Timeout=%v Unwrap=%v", connErr.Timeout(), connErr.Unwrap())
	}
}

func TestConnectionErrorTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL), WithTimeout(50*time.Millisecond))
	_, err := c.KV.Get(context.Background(), "k")
	var connErr *ConnectionError
	if !errors.As(err, &connErr) || !connErr.Timeout() {
		t.Errorf("got %v, want a timeout ConnectionError", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	for in, want := range map[string]int{"": -1, "abc": -1, "-1": -1, "0": 0, " 7 ": 7} {
		n, ok := parseRetryAfter(in)
		if (want < 0 && ok) || (want >= 0 && (!ok || n != want)) {
			t.Errorf("parseRetryAfter(%q) = %d, %v", in, n, ok)
		}
	}
}

func TestSendsUserAgent(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		envelopeJSON(t, map[string]any{})(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL), WithUserAgent("minha-app/1.2"))
	if _, err := c.IP.Self(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ua, "alicercelabs-go/"+Version+" (go") || !strings.HasSuffix(ua, " minha-app/1.2") {
		t.Errorf("got User-Agent=%q", ua)
	}
}

func TestClientStringMasksAPIKey(t *testing.T) {
	c := New("alk_segredo123")
	for _, out := range []string{fmt.Sprint(c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c)} {
		if strings.Contains(out, "segredo123") || !strings.Contains(out, "alk_***") {
			t.Errorf("got %s", out)
		}
	}
	if got := maskKey(""); got != "" {
		t.Errorf("maskKey(\"\") = %q", got)
	}
	if got := maskKey("abc"); got != "***" {
		t.Errorf("maskKey(\"abc\") = %q", got)
	}
}

func TestPathParamsAreEscaped(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.EscapedPath()
		envelopeJSON(t, map[string]any{"key": "x", "value": "y"})(w, r)
	}))
	defer srv.Close()

	c := New("tok", WithAPIBase(srv.URL))
	cases := map[string]string{
		"a?b":     "/api/v1/kv/a%3Fb",
		"cache#1": "/api/v1/kv/cache%231",
		"a/b":     "/api/v1/kv/a%2Fb",
		"50%":     "/api/v1/kv/50%25",
		"ação x":  "/api/v1/kv/a%C3%A7%C3%A3o%20x",
	}
	for key, want := range cases {
		if _, err := c.KV.Get(context.Background(), key); err != nil {
			t.Fatalf("Get(%q): %v", key, err)
		}
		if got != want {
			t.Errorf("Get(%q) hit %q, want %q", key, got, want)
		}
	}
}

func TestConcurrentLoginAndRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/user/login" {
			envelopeJSON(t, map[string]any{"token": "jwt"})(w, r)
			return
		}
		envelopeJSON(t, map[string]any{"ip": "8.8.8.8"})(w, r)
	}))
	defer srv.Close()

	c := New("", WithAPIBase(srv.URL))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); c.Auth.Login(context.Background(), "u", "p") }()
		go func() { defer wg.Done(); c.IP.Self(context.Background(), nil) }()
	}
	wg.Wait()
	if c.token() != "jwt" {
		t.Errorf("got token %q", c.token())
	}
}
