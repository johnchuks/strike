package events

import "github.com/johnbosco/strike/pkg/types"



type Consumer interface {
	Handle(ev types.InferenceEvent)
}
type EventProcessor struct {
	in <-chan types.InferenceEvent
	consumers []Consumer
}

// NewEventProcessor initializes the event processor with a new inference event channel.
func NewEventProcessor(in chan types.InferenceEvent) *EventProcessor {
	return &EventProcessor{
		in: in,
	}
}

// RegisterConsumer adds a new consumer to receive events from the processor.
func (p *EventProcessor) RegisterConsumer(consumer Consumer) {
	p.consumers = append(p.consumers, consumer)
}

// Run starts the event processor, blocking until the input channel is closed.
func (p *EventProcessor) Run() {
	for ev := range p.in {
		for _, consumer := range p.consumers {
			consumer.Handle(ev)
		}
	}
}