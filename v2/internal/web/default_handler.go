package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/kellegous/glue/logging/slog"

	"github.com/kellegous/golinks/internal"
	"github.com/kellegous/golinks/internal/store"
)

func getDefaultHandler(
	s store.Store,
	assets http.Handler,
) http.Handler {
	assets = http.StripPrefix("/s", assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		prefix := getPrefix(r)
		if prefix == "" {
			// this is the / route, serve /s/index.html
			assets.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		lg := slog.Get(ctx)

		proto, err := s.Get(ctx, prefix)
		if errors.Is(err, store.ErrLinkNotfound) {
			http.Redirect(w, r, fmt.Sprintf("/edit/%s", prefix), http.StatusTemporaryRedirect)
			return
		} else if err != nil {
			lg.ErrorContext(ctx, "failed to get link", "prefix", prefix, "error", err)
			panic("failed to get link")
		}

		link, err := internal.ToLink(proto)
		if err != nil {
			lg.ErrorContext(ctx, "failed to convert proto to link", "prefix", prefix, "error", err)
			panic("failed to convert proto to link")
		}

		if eu := link.Expand(r.URL.Path); eu != nil {
			http.Redirect(w, r, eu.URL, http.StatusTemporaryRedirect)
			return
		}

		http.NotFound(w, r)
	})
}

func getPrefix(r *http.Request) string {
	path := strings.TrimPrefix(r.URL.Path, "/")
	p, _, _ := strings.Cut(path, "/")
	return p
}
