package telegram

import (
	"errors"
	"net/http"
)

// maxCallRetries is how many extra attempts a call gets after the first one when the
// failure is one Telegram says is worth repeating. It is our own number: no page of
// core.telegram.org states a retry count. The waits double from one second, so the
// whole ladder costs 1s + 2s + 4s before the bridge is told the call failed.
const maxCallRetries = 3

// retryableCode reports whether a Telegram error code names a failure that repeating
// the same call can cure. The codes come from core.telegram.org/api/errors and the Bot
// API page, quoted in limits.go style:
//
//	420 FLOOD  "The maximum allowed number of attempts to invoke the given method with
//	           the given arguments has been reached ... Try again later"
//	500 INTERNAL "An internal server error occurred while a request was being processed
//	             ... If a client receives a 500 error ... collect as much info as
//	             possible and send it to us"
//	"any other error code other than the ones listed above ... may be considered the
//	 same as a 500 error and treated as an internal server error"
//
// 429 is the flood answer the Bot API itself returns, and its description carries the
// Retry-After delay the transport honors (client.go). 502 and 503 are the HTTP gateway
// answers a proxy gives when Telegram is unreachable; the Bot API page does not list
// them because they are not Telegram answers. A 400, 401, 403 or 404 says the request
// is wrong, so repeating it cannot help and the call stops at once.
func retryableCode(code int) bool {
	switch code {
	case http.StatusTooManyRequests, 420, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable:
		return true
	}
	return false
}

// retryableError separates a transport-side failure (connection reset, a body that is
// not JSON, a closed context) from an answer Telegram actually produced. The first is
// always worth repeating because Telegram never had a chance to answer. The second is
// repeated only when its code says so.
func retryableError(err error) bool {
	var apiErr *telegramAPIError
	if errors.As(err, &apiErr) {
		return retryableCode(apiErr.Code)
	}
	return err != nil
}
