package events

import (
	"strings"

	"github.com/johnchuks/strike/pkg/schema"
)

// defaultTenant is assigned to events that arrive without a tenant so their
// cost is still attributed somewhere rather than dropped.
const defaultTenant = "unknown"

type Consumer interface {
	Handle(ev schema.InferenceEvent)
}
type EventProcessor struct {
	in <-chan schema.InferenceEvent
	consumers []Consumer
}

// NewEventProcessor initializes the event processor with a new inference event channel.
func NewEventProcessor(in chan schema.InferenceEvent) *EventProcessor {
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
		ev = normalize(ev)
		for _, consumer := range p.consumers {
			consumer.Handle(ev)
		}
	}
}

// normalize cleans up an event before it is fanned out to consumers: it trims
// whitespace and assigns a default tenant so per-tenant cost is never dropped.
func normalize(ev schema.InferenceEvent) schema.InferenceEvent {
	ev.Model = strings.TrimSpace(ev.Model)
	ev.TenantID = strings.TrimSpace(ev.TenantID)
	if ev.TenantID == "" {
		ev.TenantID = defaultTenant
	}
	return ev
}