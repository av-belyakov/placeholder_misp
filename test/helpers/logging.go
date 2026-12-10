package helpers

import "github.com/av-belyakov/placeholder_misp/v2/interfaces"

// *** для сообщений ***
type Message struct {
	Type, Message string
}

func (m *Message) GetType() string {
	return m.Type
}

func (m *Message) SetType(v string) {
	m.Type = v
}

func (m *Message) GetMessage() string {
	return m.Message
}

func (m *Message) SetMessage(v string) {
	m.Message = v
}

// *** для логирования ***
type Logging struct {
	Ch chan interfaces.Messager
}

func NewLogging() *Logging {
	return &Logging{
		Ch: make(chan interfaces.Messager),
	}
}

func (l *Logging) GetChan() <-chan interfaces.Messager {
	return l.Ch
}

func (l *Logging) Send(msgType, msgData string) {
	l.Ch <- &Message{Type: msgType, Message: msgData}
}
