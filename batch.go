package keenetic

import "context"

type BatchCommand interface {
	Map() map[string]any
}

func (c *Client) executeBatch(ctx context.Context, commands ...BatchCommand) error {
	batch := make([]map[string]any, len(commands))
	for i, cmd := range commands {
		batch[i] = cmd.Map()
	}

	return c.Post(ctx, "/rci/", batch)
}
