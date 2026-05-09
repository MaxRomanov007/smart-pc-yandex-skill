package yaReqID

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/MaxRomanov007/smart-pc-go-lib/api/response"
	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/go-chi/render"
)

type ctxKey string

const key ctxKey = "ya-req-id"

func New(
	log *slog.Logger,
) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const component = "middlewares/ya-req-id"
			log := log.With(sl.Component(component), sl.ReqID(r))

			reqID := r.Header.Get("X-Request-Id")
			if reqID == "" {
				log.Error("Missing X-Request-Id header")
				render.JSON(w, r, response.BadRequest("Missing X-Request-Id header"))
				return
			}

			log.Info("got yandex request id", slog.String("yandex_req_id", reqID))

			ctx := context.WithValue(r.Context(), key, reqID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func FromContext(ctx context.Context) string {
	v := ctx.Value(key)
	if v == nil {
		return ""
	}
	return v.(string)
}

func FromRequest(r *http.Request) string {
	return FromContext(r.Context())
}
