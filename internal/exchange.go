package internal

type Exchange struct {
	broker *Broker
}

func (e *Exchange) Publish(key RouteKey, msg *Message) {
	for keyExist, stream := range e.broker.Streams {
		if key == keyExist {
			stream.Messages <- msg

			return
		}
	}
}
