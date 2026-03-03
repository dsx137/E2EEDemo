package notification

import "encoding/json"

type NotificationType string

const (
	NotificationTypeMsg    NotificationType = "msg"
	NotificationTypeDevice NotificationType = "dev"
)

type Envelop struct {
	Type    NotificationType `json:"type"`
	Payload string           `json:"payload"`
}

type Msg struct {
	ConversationId string `json:"conversation_id"`
}

func MakeNotificationMsg(convId string) (Envelop, error) {
	payloadBytes, err := json.Marshal(Msg{ConversationId: convId})
	if err != nil {
		return Envelop{}, err
	}

	return Envelop{
		Type:    NotificationTypeMsg,
		Payload: string(payloadBytes),
	}, nil
}

type Device struct {
}

func MakeNotificationDevice() (Envelop, error) {
	payloadBytes, err := json.Marshal(Device{})
	if err != nil {
		return Envelop{}, err
	}

	return Envelop{
		Type:    NotificationTypeDevice,
		Payload: string(payloadBytes),
	}, nil
}
