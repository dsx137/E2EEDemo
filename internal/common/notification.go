package common

import "encoding/json"

type NotificationType string

const (
	NotificationTypeMsg    NotificationType = "msg"
	NotificationTypeDevice NotificationType = "dev"
)

type NotificationEnvelop struct {
	Type    NotificationType `json:"type"`
	Payload string           `json:"payload"`
}

type NotificationMsg struct {
	ConversationId string `json:"conversation_id"`
}

func MakeNotificationMsg(convId string) (NotificationEnvelop, error) {
	payloadBytes, err := json.Marshal(NotificationMsg{ConversationId: convId})
	if err != nil {
		return NotificationEnvelop{}, err
	}

	return NotificationEnvelop{
		Type:    NotificationTypeMsg,
		Payload: string(payloadBytes),
	}, nil
}

type NotificationDevice struct {
}

func MakeNotificationDevice() (NotificationEnvelop, error) {
	payloadBytes, err := json.Marshal(NotificationDevice{})
	if err != nil {
		return NotificationEnvelop{}, err
	}

	return NotificationEnvelop{
		Type:    NotificationTypeDevice,
		Payload: string(payloadBytes),
	}, nil
}
