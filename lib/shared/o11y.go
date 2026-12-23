package shared

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"strconv"

	"github.com/orsinium-labs/josh"
)

// Equivalent to [ServerErrorC] but accepts request
// and doesn't log errors caused by client disconnecting.
func ServerErrorR(r josh.Req, msg string, err error) josh.Resp {
	ctx := r.Context()
	if errors.Is(err, context.Canceled) {
		select {
		case <-ctx.Done():
			return josh.NoResponse()
		default:
		}
	}
	return ServerErrorC(ctx, msg, err)
}

// Log the error and return InternalServerError response.
//
// The msg is included in both the response and the logs. It should be user-friendly.
// The err is included only in the logs. It should be informative for engineers.
//
// Each error includes a random code that can be used to map user complaints
// to log records.
func ServerErrorC(ctx context.Context, msg string, err error) josh.Resp {
	errCode := strconv.FormatInt(rand.Int64(), 36)[:8]

	// Write the error into the logs.
	// The logger should be always available in the context.
	// But if, for some reason, it's not, we don't want to explode the application.
	// So, we ignore it. And what else would you do, log it?!
	logger, _ := josh.CGetSingleton[*slog.Logger](ctx)
	if logger != nil {
		logger.ErrorContext(ctx, msg, "error", err, "error_code", errCode)
	}

	return josh.InternalServerError(josh.Error{
		Detail: msg,
		Code:   errCode,
	})
}
