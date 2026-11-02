package telegram

import "strconv"

// MessageIDOf reads the identity of a delivered message out of a Bot API method response.
//
// It belongs in this package because reading a Telegram response is the transport's own job:
// core.telegram.org states that the send and edit methods return the sent or edited Message
// object -- whose message_id field this file already decodes for incoming updates -- and that
// editMessageText returns True instead of a Message when there was nothing to change. So a
// response that carries no identity is a legitimate answer and not a failure: this reads the
// identity when the response has one and reports the empty string when it does not, leaving
// the caller to decide whether an identity was expected.
//
// The value is kept as text because it is stored and compared as an opaque delivery reference
// (contract.DeliveryRef), never as a number a caller arithmetic on. A JSON number arrives as a
// float64, so it is converted through int64, which is exact for every message id Telegram
// issues (Bot API ids fit in 64 bits).
func MessageIDOf(response any) string {
	switch v := response.(type) {
	case map[string]any:
		return messageIDFromFields(v)
	case map[string]string:
		return v["message_id"]
	case *TelegramMessage:
		if v == nil || v.ID == 0 {
			return ""
		}
		return strconv.FormatInt(v.ID, 10)
	}
	return ""
}

// messageIDFromFields reads message_id out of a decoded result object, tolerating the shapes a
// JSON response and a hand-built test response each produce.
func messageIDFromFields(fields map[string]any) string {
	switch id := fields["message_id"].(type) {
	case float64:
		return strconv.FormatInt(int64(id), 10)
	case int64:
		return strconv.FormatInt(id, 10)
	case int:
		return strconv.Itoa(id)
	case string:
		return id
	}
	return ""
}
