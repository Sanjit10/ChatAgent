package rabbitmq

type SimpleQueueType int

const (
	QueueTypeTransient SimpleQueueType = iota
	QueueTypeDurable
)

var QueueTypeName = map[SimpleQueueType]string{
	QueueTypeTransient: "transient",
	QueueTypeDurable:   "durable",
}

func (qt SimpleQueueType) String() string {
	return QueueTypeName[qt]
}

type AckType int

const (
	Ack AckType = iota
	NackRequeue
	NackDiscard
)
