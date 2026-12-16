package handler

import (
	"fmt"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/utils"
)

func convertDomainWebSocketEvent(value event.Event) (openapi.WebSocketMode, any, error) {
	switch e := value.(type) {
	case event.DisplayGameStarted:
		return openapi.Display, openapi.DisplayGameStartedEvent{
			Type: openapi.DisplayGameStartedEventTypeGameStarted,
			Body: openapi.EmptyObject{},
		}, nil
	case event.ParticipantGameStarted:
		return openapi.Participant, openapi.ParticipantGameStartedEvent{
			Type: openapi.ParticipantGameStartedEventTypeGameStarted,
			Body: openapi.ParticipantGameStartedBody{Card: utils.ConvertCardToOpenAPI(e.Room, e.Card)},
		}, nil
	case event.DisplayPickStarted:
		return openapi.Display, openapi.DisplayPickStartedEvent{
			Type: openapi.DisplayPickStartedEventTypePickStarted,
			Body: openapi.PickStartedBody{},
		}, nil
	case event.ParticipantPickStarted:
		return openapi.Participant, openapi.ParticipantPickStartedEvent{
			Type: openapi.ParticipantPickStartedEventTypePickStarted,
			Body: openapi.PickStartedBody{},
		}, nil
	case event.DisplayPickCanceled:
		return openapi.Display, openapi.DisplayPickCanceledEvent{
			Type: openapi.DisplayPickCanceledEventTypePickCanceled,
			Body: openapi.PickCanceledBody{},
		}, nil
	case event.ParticipantPickCanceled:
		return openapi.Participant, openapi.ParticipantPickCanceledEvent{
			Type: openapi.ParticipantPickCanceledEventTypePickCanceled,
			Body: openapi.PickCanceledBody{},
		}, nil
	case event.DisplayGameFinished:
		return openapi.Display, openapi.DisplayGameFinishedEvent{
			Type: openapi.DisplayGameFinishedEventTypeGameFinished,
			Body: openapi.DisplayGameFinishedBody{
				State:     openapi.DisplayGameFinishedBodyState(e.State),
				PickState: openapi.DisplayGameFinishedBodyPickState(e.PickState),
			},
		}, nil
	case event.ParticipantGameFinished:
		return openapi.Participant, openapi.ParticipantGameFinishedEvent{
			Type: openapi.ParticipantGameFinishedEventTypeGameFinished,
			Body: openapi.ParticipantGameFinishedBody{
				Card:      utils.ConvertCardToOpenAPI(e.Room, e.Card),
				State:     openapi.ParticipantGameFinishedBodyState(e.State),
				PickState: openapi.ParticipantGameFinishedBodyPickState(e.PickState),
			},
		}, nil
	case event.DisplayParticipantJoined:
		return openapi.Display, openapi.DisplayParticipantJoinedEvent{
			Type: openapi.DisplayParticipantJoinedEventType(openapi.ParticipantJoined),
			Body: openapi.ParticipantJoinedBody{Participant: openapi.User{UserID: string(e.UserID)}},
		}, nil
	case event.DisplayMessageCreated:
		return openapi.Display, displayMessageEvent(e.Message), nil
	case event.ParticipantMessageCreated:
		return openapi.Participant, participantMessageEvent(e.Message), nil
	case event.DisplayPickFinished:
		return openapi.Display, openapi.DisplayPickFinishedEvent{
			Type: openapi.DisplayPickFinishedEventTypePickFinished,
			Body: openapi.DisplayPickFinishedBody{
				NewActivityLog: utils.ConvertActivityLogToOpenAPI(e.Entries),
				PickedBall:     int(e.PickedBall),
				PickState:      openapi.PickState(e.PickState),
				PickedBalls:    utils.ConvertPickedBallsToOpenAPI(e.PickedBalls),
			},
		}, nil
	case event.ParticipantPickFinished:
		return openapi.Participant, openapi.ParticipantPickFinishedEvent{
			Type: openapi.ParticipantPickFinishedEventTypePickFinished,
			Body: openapi.ParticipantPickFinishedBody{
				Card:           utils.ConvertCardToOpenAPI(e.Room, e.Card),
				CardChanges:    convertCardChanges(e.Changes),
				NewActivityLog: utils.ConvertActivityLogToOpenAPI(e.Entries),
				PickedBall:     int(e.PickedBall),
				PickState:      openapi.PickState(e.PickState),
				PickedBalls:    utils.ConvertPickedBallsToOpenAPI(e.PickedBalls),
			},
		}, nil
	case event.DisplayAllPicked:
		return openapi.Display, openapi.DisplayAllPickedEvent{
			Type: openapi.DisplayAllPickedEventTypeAllPicked,
			Body: openapi.AllPickedBody{PickedBalls: utils.ConvertPickedBallsToOpenAPI(e.PickedBalls)},
		}, nil
	case event.ParticipantAllPicked:
		return openapi.Participant, openapi.ParticipantAllPickedEvent{
			Type: openapi.ParticipantAllPickedEventTypeAllPicked,
			Body: openapi.AllPickedBody{PickedBalls: utils.ConvertPickedBallsToOpenAPI(e.PickedBalls)},
		}, nil
	case event.DisplayGameSettingsUpdated:
		return openapi.Display, openapi.DisplayGameSettingsUpdatedEvent{
			Type: openapi.DisplayGameSettingsUpdatedEventTypeGameSettingsUpdated,
			Body: openapi.DisplayGameSettingsUpdatedBody{Settings: convertRoomSettingsToOpenAPI(e.Settings)},
		}, nil
	case event.ParticipantGameSettingsUpdated:
		return openapi.Participant, openapi.ParticipantGameSettingsUpdatedEvent{
			Type: openapi.ParticipantGameSettingsUpdatedEventTypeGameSettingsUpdated,
			Body: openapi.ParticipantGameSettingsUpdatedBody{Settings: convertRoomSettingsToOpenAPI(e.Settings)},
		}, nil
	case event.DisplayShowQRCode:
		return openapi.Display, openapi.DisplayShowQRCodeEvent{Type: openapi.ShowQRCode, Body: openapi.ShowQRCodeBody{}}, nil
	case event.DisplayHideQRCode:
		return openapi.Display, openapi.DisplayHideQRCodeEvent{
			Type: openapi.DisplayHideQRCodeEventTypeHideQRCode,
			Body: openapi.HideQRCodeBody{},
		}, nil
	default:
		return "", nil, fmt.Errorf("unknown domain websocket event %T", value)
	}
}

func displayMessageEvent(message model.Message) openapi.DisplayMessageCreatedEvent {
	return openapi.DisplayMessageCreatedEvent{
		Type: openapi.DisplayMessageCreatedEventTypeMessageCreated,
		Body: openapi.MessageCreatedBody{Message: convertMessageToOpenAPI(message)},
	}
}

func participantMessageEvent(message model.Message) openapi.ParticipantMessageCreatedEvent {
	return openapi.ParticipantMessageCreatedEvent{
		Type: openapi.ParticipantMessageCreatedEventTypeMessageCreated,
		Body: openapi.MessageCreatedBody{Message: convertMessageToOpenAPI(message)},
	}
}

func convertCardChanges(changes model.CardChanges) openapi.CardChanges {
	opened := make([]int, 0, len(changes.OpenedCellIndices))
	for _, index := range changes.OpenedCellIndices {
		opened = append(opened, int(index))
	}
	return openapi.CardChanges{
		OpenedCellIndices: opened,
		NewReachLines:     utils.ConvertLineIndexesToOpenAPI(changes.NewReachLines),
		NewBingoLines:     utils.ConvertLineIndexesToOpenAPI(changes.NewBingoLines),
	}
}
