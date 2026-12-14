package conveyer

import "context"

// RegisterDecorator registers a single-input, single-output data modifier stage.
func (c *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input, output chan string,
	) error,
	input, output string,
) {
	if handler == nil {
		return
	}

	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.running {
		return
	}

	inputCh := c.ensureChannel(input)
	outputCh := c.ensureChannel(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputCh)
	})
}

// RegisterMultiplexer registers a multi-input, single-output merging stage.
func (c *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	if handler == nil {
		return
	}

	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.running {
		return
	}

	inputChs := c.ensureChannels(inputs)
	outputCh := c.ensureChannel(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputChs, outputCh)
	})
}

// RegisterSeparator registers a single-input, multi-output distribution stage.
func (c *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	if handler == nil {
		return
	}

	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.running {
		return
	}

	inputCh := c.ensureChannel(input)
	outputChs := c.ensureChannels(outputs)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputChs)
	})
}

func (c *Conveyer) lookupChannel(name string) (chan string, bool) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()

	channel, exists := c.channels[name]

	return channel, exists
}

func (c *Conveyer) ensureChannel(name string) chan string {
	if existing, exists := c.channels[name]; exists {
		return existing
	}

	created := make(chan string, c.chanSize)
	c.channels[name] = created

	return created
}

func (c *Conveyer) ensureChannels(names []string) []chan string {
	resolved := make([]chan string, 0, len(names))

	for _, name := range names {
		resolved = append(resolved, c.ensureChannel(name))
	}

	return resolved
}
