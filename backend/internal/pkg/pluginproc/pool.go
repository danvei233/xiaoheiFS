// Package pluginproc owns child processes for a single server run.
package pluginproc

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/rs/zerolog/log"
)

// Pool tracks all clients, including probes, staged upgrades and draining versions.
// Its zero value is ready for use. Shutdown is terminal for this server run.
type Pool struct {
	mu     sync.Mutex
	closed bool
	live   map[*Client]struct{}
}

// Client serializes shutdown between the owner and normal plugin retirement.
type Client struct {
	owner   *Pool
	client  *plugin.Client
	once    sync.Once
	started chan struct{}
	process *os.Process
	release func()
}

// Open registers ownership before launch so shutdown cannot miss a concurrent start.
func (p *Pool) Open(cfg *plugin.ClientConfig) (*Client, plugin.ClientProtocol, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, nil, context.Canceled
	}
	if p.live == nil {
		p.live = make(map[*Client]struct{})
	}
	protect(cfg.Cmd)
	if cfg.StartTimeout == 0 {
		cfg.StartTimeout = 10 * time.Second
	}
	c := &Client{owner: p, client: plugin.NewClient(cfg), started: make(chan struct{})}
	p.live[c] = struct{}{}
	p.mu.Unlock()

	_, err := c.client.Start()
	c.process = cfg.Cmd.Process
	if err == nil {
		c.release, err = attach(c.process)
	}
	var rpc plugin.ClientProtocol
	if err == nil {
		rpc, err = c.client.Client()
	}
	close(c.started)
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if err == nil && closed {
		err = context.Canceled
	}
	if err != nil {
		c.Kill()
		return nil, nil, err
	}
	return c, rpc, nil
}

// Exited reports whether the child has stopped.
func (c *Client) Exited() bool { return c.client.Exited() }

// Kill asks the plugin to exit via go-plugin and waits for the child to be reaped.
func (c *Client) Kill() {
	c.once.Do(func() {
		<-c.started
		c.client.Kill()
		if c.release != nil {
			c.release()
		}
		c.owner.mu.Lock()
		delete(c.owner.live, c)
		c.owner.mu.Unlock()
	})
}

// Close rejects launches first, then stops only this server's children in parallel.
func (p *Pool) Close(ctx context.Context) error {
	p.mu.Lock()
	p.closed = true
	children := make([]*Client, 0, len(p.live))
	for c := range p.live {
		children = append(children, c)
	}
	p.mu.Unlock()
	if len(children) == 0 {
		return nil
	}
	done := make(chan struct{}, len(children))
	for _, c := range children {
		go func() { c.Kill(); done <- struct{}{} }()
	}
	for range children {
		select {
		case <-done:
		case <-ctx.Done():
			for _, c := range children {
				select {
				case <-c.started:
					if c.process != nil {
						_ = c.process.Kill()
					}
				default:
				}
			}
			log.Warn().Int("children", len(children)).Msg("插件退出超时，强制回收本次主控的子进程")
			return ctx.Err()
		}
	}
	log.Info().Int("children", len(children)).Msg("主控退出，插件已回收")
	return nil
}
