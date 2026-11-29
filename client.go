// Package alicercelabs is the official Go SDK for AlicerceLabs
// (https://alicercelabs.com.br) — basic API infrastructure for building in
// Brazil: IP, CEP, DNS, email, queues, an edge database, WASM execution
// and more, all behind one auth scheme and one response envelope.
//
//	client := alicercelabs.New("alk_...")
//	endereco, err := client.CEP.Get(ctx, "01310100", nil)
//
// Every product API is a field on Client (Client.IP, Client.CEP, ...),
// plus Client.Auth (register/login/profile) and Client.Account (your own
// API keys and usage analytics).
package alicercelabs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Version is this SDK's version, sent in the User-Agent header.
const Version = "0.2.0"

const (
	// DefaultAPIBase is the product API host — every resource except Auth
	// (register/login/me) and Account (api keys, usage) lives here.
	DefaultAPIBase = "https://api.alicercelabs.com.br"
	// DefaultAccountBase is the panel/account API host — Client.Account's
	// endpoints (API keys, usage analytics) live here.
	DefaultAccountBase = "https://app.alicercelabs.com.br"

	// DefaultMaxRetries is how many times an idempotent request (GET, PUT,
	// DELETE) is retried after a 502, 504, a connection error, or a
	// 429/503 that carries Retry-After.
	DefaultMaxRetries = 2
	// DefaultMaxRetryWait is the longest Retry-After the SDK waits out on
	// its own. A longer one (the hourly quota window, the 30s the API asks
	// for when its Redis is down) comes back as an *APIError right away,
	// with RetryAfter set, so the caller decides.
	DefaultMaxRetryWait = 5 * time.Second

	// maxResponseBytes caps how much of a response body the SDK reads.
	maxResponseBytes = 256 << 20
	retryBaseDelay   = 200 * time.Millisecond
)

// Client is the SDK entry point. Construct one with New and reuse it —
// it holds no per-request state beyond your credentials, and is safe for
// concurrent use. Set APIKey before sharing the Client between
// goroutines: Auth.Login and Auth.Register update it under a lock, a
// direct assignment does not.
type Client struct {
	APIKey      string
	APIBase     string
	AccountBase string
	HTTPClient  *http.Client
	// MaxRetries is how many extra attempts an idempotent request gets.
	// Zero disables retries. See DefaultMaxRetries.
	MaxRetries int
	// MaxRetryWait caps the Retry-After the SDK is willing to sleep
	// through. See DefaultMaxRetryWait.
	MaxRetryWait time.Duration

	mu        sync.RWMutex
	userAgent string
	uaSuffix  string

	IP         *IPService
	CEP        *CEPService
	CNPJ       *CNPJService
	CPF        *CPFService
	Feriados   *FeriadosService
	DiasUteis  *DiasUteisService
	ISBN       *ISBNService
	IBGE       *IBGEService
	Bancos     *BancosService
	NCM        *NCMService
	OMS        *OMSService
	Cambio     *CambioService
	Taxas      *TaxasService
	RegistroBR *RegistroBRService
	PIX        *PIXService
	DNS        *DNSService
	Email      *EmailService
	SSL        *SSLService
	Maps       *MapsService
	Trust      *TrustService
	KV         *KVService
	Queue      *QueueService
	EdgeDB     *EdgeDBService
	Cron       *CronService
	UpTime     *UpTimeService
	QRCode     *QRCodeService
	Imagem     *ImagemService
	Templating *TemplatingService
	Functions  *FunctionsService
	Auth       *AuthService
	Account    *AccountService
}

// Option configures a Client at construction time. See WithAPIBase,
// WithAccountBase, WithHTTPClient, WithTimeout, WithMaxRetries,
// WithMaxRetryWait and WithUserAgent.
type Option func(*Client)

// WithAPIBase overrides the product API host — only needed for local
// development against a self-hosted instance.
func WithAPIBase(base string) Option {
	return func(c *Client) { c.APIBase = strings.TrimRight(base, "/") }
}

// WithAccountBase overrides the panel/account API host.
func WithAccountBase(base string) Option {
	return func(c *Client) { c.AccountBase = strings.TrimRight(base, "/") }
}

// WithHTTPClient replaces the underlying *http.Client entirely — for
// custom transports, proxies, or test doubles.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.HTTPClient = hc }
}

// WithTimeout sets the HTTP client's timeout. Ignored if combined with
// WithHTTPClient (that option replaces the client wholesale) — pass it
// before WithHTTPClient if you want both, or set Timeout on your own
// *http.Client instead.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.HTTPClient.Timeout = d }
}

// WithMaxRetries sets how many times an idempotent request is retried.
// 0 turns retries off.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.MaxRetries = n }
}

// WithMaxRetryWait sets the longest Retry-After the SDK sleeps through
// before retrying. Anything longer is returned as an error immediately.
func WithMaxRetryWait(d time.Duration) Option {
	return func(c *Client) { c.MaxRetryWait = d }
}

// WithUserAgent appends an identifier for your application to the
// User-Agent header (e.g. "minha-app/1.2").
func WithUserAgent(suffix string) Option {
	return func(c *Client) { c.uaSuffix = strings.TrimSpace(suffix) }
}

// New builds a Client. apiKey is an API key (alk_...) created in the
// panel, the recommended credential: it doesn't expire. A JWT from
// Auth.Login/Register also works, sent the same way. Leave it empty for
// the open lookup APIs (smaller anonymous quota), or if you're about to
// call Auth.Register or Auth.Login: both store the resulting token on the
// client automatically.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		APIKey:       apiKey,
		APIBase:      DefaultAPIBase,
		AccountBase:  DefaultAccountBase,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
		MaxRetries:   DefaultMaxRetries,
		MaxRetryWait: DefaultMaxRetryWait,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.userAgent = fmt.Sprintf("alicercelabs-go/%s (%s; %s/%s)", Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
	if c.uaSuffix != "" {
		c.userAgent += " " + c.uaSuffix
	}

	c.IP = &IPService{c}
	c.CEP = &CEPService{c}
	c.CNPJ = &CNPJService{c}
	c.CPF = &CPFService{c}
	c.Feriados = &FeriadosService{c}
	c.DiasUteis = &DiasUteisService{c}
	c.ISBN = &ISBNService{c}
	c.IBGE = &IBGEService{c}
	c.Bancos = &BancosService{c}
	c.NCM = &NCMService{c}
	c.OMS = &OMSService{c}
	c.Cambio = &CambioService{c}
	c.Taxas = &TaxasService{c}
	c.RegistroBR = &RegistroBRService{c}
	c.PIX = &PIXService{c}
	c.DNS = &DNSService{c}
	c.Email = &EmailService{c}
	c.SSL = &SSLService{c}
	c.Maps = &MapsService{c}
	c.Trust = &TrustService{c}
	c.KV = &KVService{c}
	c.Queue = &QueueService{c}
	c.EdgeDB = &EdgeDBService{c}
	c.Cron = &CronService{c}
	c.UpTime = &UpTimeService{c}
	c.QRCode = &QRCodeService{c}
	c.Imagem = &ImagemService{c}
	c.Templating = &TemplatingService{c}
	c.Functions = &FunctionsService{c}
	c.Auth = &AuthService{c}
	c.Account = &AccountService{c: c, APIKeys: &APIKeysService{c}}
	return c
}

// String describes the client without its credential, so printing or
// logging it (fmt's %v and %+v) never leaks the API key.
func (c *Client) String() string {
	return fmt.Sprintf("alicercelabs.Client{APIBase: %q, AccountBase: %q, APIKey: %q}", c.APIBase, c.AccountBase, maskKey(c.token()))
}

// GoString is String for %#v.
func (c *Client) GoString() string { return c.String() }

func maskKey(k string) string {
	if k == "" {
		return ""
	}
	if len(k) <= 4 {
		return "***"
	}
	return k[:4] + "***"
}

func (c *Client) token() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.APIKey
}

func (c *Client) setToken(t string) {
	c.mu.Lock()
	c.APIKey = t
	c.mu.Unlock()
}

// envelope mirrors web/shared/response.go's APIResponse — the shape every
// JSON endpoint answers with.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   string          `json:"error,omitempty"`
	Meta    *struct {
		ElapsedMs int64  `json:"elapsed_ms,omitempty"`
		RequestID string `json:"request_id,omitempty"`
	} `json:"meta,omitempty"`
}

// BinaryResponse is what the raw-bytes endpoints return: QRCode.Generate,
// Imagem.Transform, Templating.Invoice, Functions.Invoke. StatusCode and
// Header matter most for Functions.Invoke — its response is whatever the
// client's own deployed function set, not a fixed content type like the
// other three.
type BinaryResponse struct {
	Content     []byte
	ContentType string
	StatusCode  int
	Header      http.Header
}

// Save writes the response body to path — the common thing you want to do
// with a generated image or PDF.
func (b *BinaryResponse) Save(path string) error {
	return os.WriteFile(path, b.Content, 0o644)
}

func (c *Client) authHeader(req *http.Request) {
	if t := c.token(); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
}

// doJSON calls a JSON-envelope endpoint and decodes its "data" field into
// out (a pointer). out may be nil for endpoints with no meaningful
// response body (a 200 with just {"message": "..."} you don't care about).
func (c *Client) doJSON(ctx context.Context, method, base, path string, query url.Values, body io.Reader, out any) error {
	resp, err := c.rawDo(ctx, method, base, path, query, body, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := readBody(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		return apiErrorFromBody(resp, respBody)
	}
	if out == nil || len(respBody) == 0 {
		return nil
	}
	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("alicercelabs: decode response envelope: %w", err)
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("alicercelabs: decode response data: %w", err)
	}
	return nil
}

// doRaw calls one of the raw-bytes endpoints. Errors from these still come
// back as the normal JSON envelope, so error handling is unchanged — only
// the success path is bytes instead of JSON.
func (c *Client) doRaw(ctx context.Context, method, base, path string, query url.Values, body io.Reader, headers map[string]string) (*BinaryResponse, error) {
	resp, err := c.rawDo(ctx, method, base, path, query, body, headers)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := readBody(resp)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, apiErrorFromBody(resp, respBody)
	}
	return &BinaryResponse{
		Content:     respBody,
		ContentType: resp.Header.Get("Content-Type"),
		StatusCode:  resp.StatusCode,
		Header:      resp.Header,
	}, nil
}

func readBody(resp *http.Response) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, &ConnectionError{Err: fmt.Errorf("read response body: %w", err)}
	}
	if len(b) > maxResponseBytes {
		return nil, fmt.Errorf("alicercelabs: response body larger than %d bytes", maxResponseBytes)
	}
	return b, nil
}

// rawDo sends the request, retrying idempotent methods (GET, PUT,
// DELETE) up to MaxRetries times: on 502/504 and connection errors with
// exponential backoff and jitter, and on 429/503 only when Retry-After
// says how long to wait (and it's within MaxRetryWait). POST is never
// retried.
func (c *Client) rawDo(ctx context.Context, method, base, path string, query url.Values, body io.Reader, headers map[string]string) (*http.Response, error) {
	u := base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var payload []byte
	if body != nil {
		b, err := io.ReadAll(body)
		if err != nil {
			return nil, fmt.Errorf("alicercelabs: read request body: %w", err)
		}
		payload = b
	}
	retryable := isIdempotent(method)

	for attempt := 0; ; attempt++ {
		var reqBody io.Reader
		if body != nil {
			reqBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
		if err != nil {
			return nil, fmt.Errorf("alicercelabs: build request: %w", err)
		}
		req.Header.Set("User-Agent", c.userAgent)
		c.authHeader(req)
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			connErr := &ConnectionError{Err: err}
			if !retryable || attempt >= c.MaxRetries || ctx.Err() != nil || connErr.Timeout() {
				return nil, connErr
			}
			if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return nil, connErr
			}
			continue
		}

		if !retryable || attempt >= c.MaxRetries || !isRetryableStatus(resp.StatusCode) {
			return resp, nil
		}
		wait, ok := c.retryWait(resp, attempt)
		if !ok {
			return resp, nil
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if err := sleepCtx(ctx, wait); err != nil {
			return nil, fmt.Errorf("alicercelabs: %w", err)
		}
	}
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	}
	return false
}

func isRetryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// retryWait returns how long to wait before the next attempt, or false
// when the response shouldn't be retried: the server asked for longer
// than MaxRetryWait, or it's a 429/503 without Retry-After. The API also
// answers 503 for things a retry won't fix (Maps with an address the
// geocoder can't find, a database that isn't configured), and each retry
// would spend quota, so only a 503 that says when to come back is retried.
func (c *Client) retryWait(resp *http.Response, attempt int) (time.Duration, bool) {
	if n, ok := parseRetryAfter(resp.Header.Get("Retry-After")); ok {
		d := time.Duration(n) * time.Second
		if d > c.MaxRetryWait {
			return 0, false
		}
		return d, true
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		return 0, false
	}
	return backoff(attempt), true
}

func backoff(attempt int) time.Duration {
	d := retryBaseDelay << attempt
	return d/2 + rand.N(d/2+1)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func parseRetryAfter(v string) (int, bool) {
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func apiErrorFromBody(resp *http.Response, body []byte) *APIError {
	apiErr := &APIError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("unexpected response (status %d)", resp.StatusCode)}
	var env envelope
	if json.Unmarshal(body, &env) == nil {
		if env.Error != "" {
			apiErr.Message = env.Error
		}
		if env.Meta != nil {
			apiErr.RequestID = env.Meta.RequestID
		}
	}
	if n, ok := parseRetryAfter(resp.Header.Get("Retry-After")); ok {
		apiErr.RetryAfter = n
	}
	return apiErr
}

// pathSeg escapes one path parameter, so a KV key like "a?b" or a value
// with "/", "#" or "%" can't turn into a different URL.
func pathSeg(s string) string { return url.PathEscape(s) }

// jsonBody marshals v to a *bytes.Reader for use as a request body — a
// small helper so resource methods don't each repeat the
// marshal-then-wrap dance.
func jsonBody(v any) (io.Reader, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("alicercelabs: encode request body: %w", err)
	}
	return bytes.NewReader(b), nil
}
