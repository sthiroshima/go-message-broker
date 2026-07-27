package internal

type Consumer struct {
	broker *Broker
}

func (c *Consumer) Subscribe(key RouteKey) (error, chan *Message) {
	if err, stream := c.broker.RegisterStream(key); err != nil {
		return err, nil
	} else {
		return nil, stream.Messages
	}
}
