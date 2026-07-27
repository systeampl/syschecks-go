package syschecks

import (
	"context"
	"errors"
	"net/http"

	"github.com/systeampl/syschecks-go/models"
)

// Version is the SDK release, sent as part of the User-Agent header.
const Version = "0.2.0"

// Client is the entry point to the Syschecks API. Every endpoint hangs off a
// resource namespace, e.g. c.Checks.ListChecks(ctx, nil).
type Client struct {
	core *models.ClientWithResponses
	resourceSet
}

type config struct {
	httpClient models.HttpRequestDoer
	editors    []models.RequestEditorFn
}

// Option configures a Client.
type Option func(*config)

// WithHTTPClient sets the underlying HTTP client used for every request.
func WithHTTPClient(h *http.Client) Option {
	return func(c *config) { c.httpClient = h }
}

// WithRequestEditor registers a hook invoked on every outgoing request, after
// the built-in authentication header is applied. Useful for tracing or custom
// headers.
func WithRequestEditor(fn func(ctx context.Context, req *http.Request) error) Option {
	return func(c *config) { c.editors = append(c.editors, fn) }
}

// New returns a Client authenticated with a personal access token. baseURL is
// the API root, e.g. "https://api.syschecks.com".
func New(baseURL, token string, opts ...Option) (*Client, error) {
	if baseURL == "" {
		return nil, errors.New("syschecks: baseURL is required")
	}
	if token == "" {
		return nil, errors.New("syschecks: token is required")
	}

	cfg := config{httpClient: http.DefaultClient}
	for _, o := range opts {
		o(&cfg)
	}

	clientOpts := []models.ClientOption{
		models.WithHTTPClient(cfg.httpClient),
		models.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("User-Agent", "syschecks-go/"+Version)
			return nil
		}),
	}
	for _, e := range cfg.editors {
		clientOpts = append(clientOpts, models.WithRequestEditorFn(e))
	}

	core, err := models.NewClientWithResponses(baseURL, clientOpts...)
	if err != nil {
		return nil, err
	}
	return &Client{core: core, resourceSet: newResourceSet(core)}, nil
}
