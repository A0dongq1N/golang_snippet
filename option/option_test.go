package option

type Message struct {
	ID   int
	Text string
}

func NewMessage(id int, text string) *Message {
	return &Message{
		ID:   id,
		Text: text,
	}
}

type Option func(*Message)

func WithID(id int) Option {
	return func(m *Message) {
		m.ID = id
	}
}

func (m *Message) SetID(id int) {
	m.ID = id
}

func (m *Message) SetText(text string) {
	m.Text = text
}

func (m *Message) GetID() int {
	return m.ID
}

func (m *Message) GetText() string {
	return m.Text
}
