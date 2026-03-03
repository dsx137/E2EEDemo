package common

type Conversation struct {
	Id       string    `json:"id"`
	Members  []UserId  `json:"members"`
	Messages []Message `json:"messages"`
}

func NewConversation(id string) *Conversation {
	return &Conversation{
		Id:       id,
		Members:  make([]UserId, 0),
		Messages: make([]Message, 0),
	}
}
