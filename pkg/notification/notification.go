package notification

import "encoding/json"

type NotificationType string

const (
	NotificationTypeMsg     NotificationType = "msg"
	NotificationTypeControl NotificationType = "ctl"
)

type Notification struct {
	Type    NotificationType `json:"type"`
	Payload string           `json:"payload"`
}

type PayloadMsg struct {
	ConversationId string `json:"conversation_id"`
}

func MakeNotificationMsg(convId string) (Notification, error) {
	payloadBytes, err := json.Marshal(PayloadMsg{ConversationId: convId})
	if err != nil {
		return Notification{}, err
	}

	return Notification{
		Type:    NotificationTypeMsg,
		Payload: string(payloadBytes),
	}, nil
}

type PayloadDevice struct {
}

func MakeNotificationDevice() (Notification, error) {
	payloadBytes, err := json.Marshal(PayloadDevice{})
	if err != nil {
		return Notification{}, err
	}

	return Notification{
		Type:    NotificationTypeControl,
		Payload: string(payloadBytes),
	}, nil
}
