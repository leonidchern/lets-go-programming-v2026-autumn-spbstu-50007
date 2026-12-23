package pipeline

import "context"

func (p *Pipeline) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return
	}

	in, out := p.ensureChannel(input), p.ensureChannel(output)
	p.workers = append(p.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return
	}

	in := p.ensureChannels(inputs)
	out := p.ensureChannel(output)
	p.workers = append(p.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return
	}

	in := p.ensureChannel(input)
	out := p.ensureChannels(outputs)
	p.workers = append(p.workers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) ensureChannel(name string) chan string {
	ch, ok := p.channels[name]
	if !ok {
		ch = make(chan string, p.bufSize)
		p.channels[name] = ch
	}

	return ch
}

func (p *Pipeline) ensureChannels(names []string) []chan string {
	result := make([]chan string, len(names))

	for i, name := range names {
		result[i] = p.ensureChannel(name)
	}

	return result
}
