package rabbit

import (
	"github.com/streadway/amqp"
)

func DeclareRoomCountConsume(ch *amqp.Channel) (<-chan amqp.Delivery, error) {
	_, err := ch.QueueDeclare(
		"room_count_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	roomCount, _ := ch.Consume(
		"room_count_queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	return roomCount, nil
}
