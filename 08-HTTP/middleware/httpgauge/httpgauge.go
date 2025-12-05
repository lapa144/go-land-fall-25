//go:build !solution

package httpgauge

import (
	"fmt"
	"net/http"
	"sort"
	"sync"

	"github.com/go-chi/chi/v5"
)

type Gauge struct {
	mu  sync.Mutex
	met map[string]int
}

func New() *Gauge {
	return &Gauge{
		met: make(map[string]int),
	}
}

func (g *Gauge) Snapshot() map[string]int {
	g.mu.Lock()
	defer g.mu.Unlock()

	out := make(map[string]int, len(g.met))
	for k, v := range g.met {
		out[k] = v
	}

	return out
}

func (g *Gauge) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	snap := g.Snapshot()

	keys := make([]string, 0, len(snap))
	for k := range snap {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		fmt.Fprintf(w, "%s %d\n", k, snap[k])
	}
}

func (g *Gauge) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			pattern := ""

			if rctx := chi.RouteContext(r.Context()); rctx != nil {
				pattern = rctx.RoutePattern()
			}

			if pattern == "" {
				pattern = r.URL.Path
			}

			g.mu.Lock()
			g.met[pattern]++
			g.mu.Unlock()
		}()

		next.ServeHTTP(w, r)
	})
}
