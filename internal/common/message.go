package common

type MessageType string

const (
	MessageTypeText MessageType = "text"
)

type Message struct {
	Sequence int `json:"sequence"`

	UserId  UserId      `json:"user_id"`
	Type    MessageType `json:"type"`
	Payload string      `json:"content"`
}

func MakeMessage(sequence int, userId UserId, msgType MessageType, payload string) Message {
	return Message{
		Sequence: sequence,
		UserId:   userId,
		Type:     msgType,
		Payload:  payload,
	}
}
