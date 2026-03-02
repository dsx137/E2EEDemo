package storer

type Storer struct {
	conversation *Conversation
}

func NewStorer() *Storer {
	return &Storer{
		conversation: NewConversation(),
	}
}

func (s *Storer) Conversation() *Conversation {
	return s.conversation
}
