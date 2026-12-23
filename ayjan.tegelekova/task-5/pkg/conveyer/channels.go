package conveyer

// ensureChannel возвращает канал по имени, при отсутствии — создаёт его
// с буфером размера size.
func ensureChannel(channels map[string]chan string, name string, size int) chan string {
	if ch, ok := channels[name]; ok {
		return ch
	}

	ch := make(chan string, size)
	channels[name] = ch

	return ch
}

// ensureChannels возвращает срез каналов по списку имён.
func ensureChannels(channels map[string]chan string, names []string, size int) []chan string {
	resolved := make([]chan string, 0, len(names))

	for _, name := range names {
		resolved = append(resolved, ensureChannel(channels, name, size))
	}

	return resolved
}
