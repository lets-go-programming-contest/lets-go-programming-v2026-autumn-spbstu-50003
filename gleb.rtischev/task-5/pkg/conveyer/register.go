package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handle func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handle func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handle func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

func (c *Conveyer) channel(name string) chan string {
	channel := c.channels[name]
	if channel == nil {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	result := make([]chan string, len(names))
	for i, name := range names {
		result[i] = c.channel(name)
	}

	return result
}
