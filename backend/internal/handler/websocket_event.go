package handler

import (
	"encoding/json"
	"fmt"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func marshalWebSocketEvent(mode openapi.WebSocketMode, event any) ([]byte, error) {
	payload, ok, err := marshalWebSocketEventForMode(mode, event)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%T does not match websocket mode %q", event, mode)
	}
	return payload, nil
}

func marshalWebSocketEventForMode(mode openapi.WebSocketMode, event any) ([]byte, bool, error) {
	openapiEvent, ok, err := openapiWebSocketEvent(mode, event)
	if err != nil || !ok {
		return nil, ok, err
	}
	payload, err := json.Marshal(openapiEvent)
	return payload, true, err
}

func openapiWebSocketEvent(mode openapi.WebSocketMode, value any) (any, bool, error) {
	if !mode.Valid() {
		return nil, false, fmt.Errorf("unknown websocket mode %q", mode)
	}
	switch e := value.(type) {
	case openapi.ParticipantInitializedEvent:
		return e, mode == openapi.Participant, nil
	case openapi.DisplayInitializedEvent:
		return e, mode == openapi.Display, nil
	case event.Event:
		target, payload, err := convertDomainWebSocketEvent(e)
		return payload, target == mode, err
	default:
		return nil, false, fmt.Errorf("unknown websocket event %T", value)
	}
}
