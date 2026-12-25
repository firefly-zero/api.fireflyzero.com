package lib

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/installer"
	"github.com/firefly-zero/api.fireflyzero.com/lib/publishing"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shop"
	"github.com/golang-jwt/jwt/v5"
	"github.com/orsinium-labs/josh"
	"github.com/orsinium-labs/josh/middlewares"
	"github.com/stripe/stripe-go/v84"
)

var ServerErrorR = shared.ServerErrorR

type Server struct {
	Logger  *slog.Logger
	Config  shared.Config
	KeyFunc jwt.Keyfunc
	Clock   shared.Clock
	Stripe  *stripe.Client
	Cache   Cache
	Devices installer.Devices
	Queries *db.Queries
}

func wrap(s Server, h josh.Handler) http.HandlerFunc {
	h = withUserInfo(h)
	h = middlewares.Auth(shared.AuthValidator(s.KeyFunc), h)
	return wrapNoAuth(s, h)
}

func wrapNoAuth(s Server, h josh.Handler) http.HandlerFunc {
	h = withHeaders(h)
	h = middlewares.With6(
		s.Config,
		s.Clock,
		s.Stripe,
		s.Cache,
		s.Devices,
		s.Queries,
		h,
	)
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
		// Shop.
		"/products":      {GET: wrapNoAuth(s, withCache(10*time.Minute, shop.ListProducts))},
		"/goal":          {GET: wrapNoAuth(s, withCache(5*time.Minute, shop.GetGoal))},
		"/rates":         {GET: wrapNoAuth(s, withCache(5*time.Minute, shop.GetExchangeRates))},
		"/checkout":      {POST: wrap(s, shop.WithCustomer(shop.CheckoutOrder))},
		"/order/{order}": {GET: wrap(s, shop.WithCustomer(shop.GetOrder))},
		"/orders":        {GET: wrap(s, shop.WithCustomer(shop.ListOrders))},
		"/shipping":      {POST: wrap(s, shop.WithCustomer(shop.QueryShipping))},

		// Publishing: anonymous endpoints.
		"/categories":     {GET: wrapNoAuth(s, withCache(time.Hour, publishing.ListCategories))},
		"/publishers":     {GET: wrapNoAuth(s, withCache(10*time.Minute, publishing.ListPublishers))},
		"/apps":           {GET: wrapNoAuth(s, withCache(10*time.Minute, publishing.ListApps))},
		"/app/{app}":      {GET: wrapNoAuth(s, publishing.GetApp)},
		"/publisher/{id}": {GET: wrapNoAuth(s, withCache(10*time.Minute, publishing.GetPublisher))},

		// Publishing: management endpoints.
		"/publisher/apps": {GET: wrap(s, publishing.WithMe(publishing.ListMyApps))},
		"/publisher/app":  {POST: wrap(s, publishing.WithMe(publishing.AddApp))},
		"/publisher": {
			GET:  wrap(s, publishing.WithMe(publishing.GetMyPublisher)),
			POST: wrap(s, publishing.AddPublisher),
		},

		// Installer.
		"/upload/{id}":   {POST: wrapNoAuth(s, josh.Unwrap(installer.UploadFile))},
		"/download/{id}": {GET: wrapNoAuth(s, josh.Unwrap(installer.DownloadFile))},

		// Health checks.
		"/healthz/live":  {GET: Live},
		"/healthz/ready": {GET: Ready},
		"/healthz/start": {GET: Start},
	}
	if s.Config.Debug {
		router["/dev/token"] = josh.Endpoint{
			GET: josh.Wrap(middlewares.With2(s.Config, s.Logger, shared.GenerateToken)),
		}
	}
	return router
}
