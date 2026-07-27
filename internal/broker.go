package internal

import (
	"fmt"
)

type RouteKey string

type Broker struct {
	Streams map[RouteKey]*MessageStream
}

func NewBroker() *Broker {
	return &Broker{
		make(map[RouteKey]*MessageStream),
	}
}

type MessageStream struct {
	Messages chan *Message
}

func (q *Broker) RegisterStream(key RouteKey) (error, *MessageStream) {
	if _, ok := q.Streams[key]; ok {
		return fmt.Errorf("Stream type already exist: %s", key), nil
	}

	newStream := &MessageStream{
		Messages: make(chan *Message, 100),
	}
	q.Streams[key] = newStream

	return nil, newStream
}

func (q *Broker) Push(key RouteKey, msg *Message) (error, bool) {
	if _, ok := q.Streams[key]; !ok {
		return fmt.Errorf("Stream type not found: %s", key), false
	}

	q.Streams[key].Messages <- msg
	return nil, true
}

func (q *Broker) Pop(key RouteKey) (error, *Message) {
	if _, ok := q.Streams[key]; !ok {
		return fmt.Errorf("Stream type not found: %s", key), nil
	}

	return nil, <-q.Streams[key].Messages
}
