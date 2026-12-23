package lib

import (
	"log/slog"
	"maps"
	"net/http"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/installer"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/golang-jwt/jwt/v5"
	"github.com/orsinium-labs/josh"
	"github.com/orsinium-labs/josh/middlewares"
	"github.com/stripe/stripe-go/v84"
)

type Clock func() time.Time

var ServerErrorR = shared.ServerErrorR

type Server struct {
	Logger  *slog.Logger
	Config  shared.Config
	KeyFunc jwt.Keyfunc
	Clock   Clock
	Stripe  *stripe.Client
	Cache   Cache
}

func wrap(s Server, h josh.Handler) http.HandlerFunc {
	h = withUserInfo(h)
	h = middlewares.Auth(shared.AuthValidator(s.KeyFunc), h)
	return wrapNoAuth(s, h)
}

func wrapNoAuth(s Server, h josh.Handler) http.HandlerFunc {
	h = withHeaders(h)
	h = middlewares.With4(s.Config, s.Clock, s.Stripe, s.Cache, h)
	// Register Sentry before Recover because it re-raises panics.
	if s.Config.SentryDSN != "" {
		h = Sentry(h)
	}
	// Register Recover after all middlewares but before logger
	// so that recover has access to the logger.
	if !s.Config.Debug {
		h = middlewares.Recover(h)
	}
	h = middlewares.WithLogger(s.Logger, h)
	return josh.Wrap(h)
}

// Add all app endpoints into the global HTTP mux.
func (s Server) RegisterEndpoints(mux *http.ServeMux) {
	router := s.getRouter()
	router.Register(mux)
}

func (s Server) getRouter() josh.Router {
	router := josh.Router{
		"/products":      {GET: wrapNoAuth(s, withCache(10*time.Minute, listProducts))},
		"/goal":          {GET: wrapNoAuth(s, withCache(5*time.Minute, getGoal))},
		"/rates":         {GET: wrapNoAuth(s, withCache(5*time.Minute, getExchangeRates))},
		"/checkout":      {POST: wrap(s, withCustomer(checkoutOrder))},
		"/order/{order}": {GET: wrap(s, withCustomer(getOrder))},
		"/orders":        {GET: wrap(s, withCustomer(listOrders))},
		"/shipping":      {POST: wrap(s, withCustomer(queryShipping))},
		// Health checks.
		"/healthz/live":  {GET: Live},
		"/healthz/ready": {GET: Ready},
		"/healthz/start": {GET: Start},
	}
	maps.Copy(router, installer.NewRouter())
	if s.Config.Debug {
		router["/dev/token"] = josh.Endpoint{
			GET: josh.Wrap(middlewares.With2(s.Config, s.Logger, shared.GenerateToken)),
		}
	}
	return router
}
