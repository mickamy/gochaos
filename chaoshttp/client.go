package chaoshttp

import (
	"net/http"

	"github.com/mickamy/gochaos/chaos"
)

// RT is a RoundTripper adapter that injects faults before delegating the request.
// If Engine is nil or disabled, RoundTrip behaves like the base transport.
type RT struct {
	Base   http.RoundTripper
	Engine *chaos.Engine
	Tag    string
}

func (rt *RT) RoundTrip(req *http.Request) (*http.Response, error) {
	if rt.Engine != nil {
		if err := rt.Engine.Maybe(req.Context(), rt.Tag); err != nil {
			return nil, err
		}
	}
	base := rt.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

// Client returns an *http.Client using RT with the given engine and tag.
func Client(engine *chaos.Engine, tag string) *http.Client {
	return &http.Client{Transport: &RT{Engine: engine, Tag: tag}}
}
