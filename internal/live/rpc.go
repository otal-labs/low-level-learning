package live

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// rpc is JSON-RPC over the input and output of a language server.
type rpc struct {
	notify func(method string, params json.RawMessage)
	done   chan struct{} // closed when the other side is gone
	heard  atomic.Int64  // when it said something last

	mu      sync.Mutex
	in      io.WriteCloser
	last    int
	waiting map[int]chan reply
}

type reply struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func newRPC(in io.WriteCloser, out io.Reader, notify func(string, json.RawMessage)) *rpc {
	c := &rpc{notify: notify, done: make(chan struct{}), in: in, waiting: map[int]chan reply{}}
	go func() {
		defer close(c.done)
		c.read(bufio.NewReader(out))
	}()

	return c
}

// read takes the messages until the output ends.
func (c *rpc) read(out *bufio.Reader) {
	for {
		header, err := textproto.NewReader(out).ReadMIMEHeader()
		if err != nil {
			return
		}
		size, err := strconv.Atoi(header.Get("Content-Length"))
		if err != nil || size < 0 || size > 64<<20 {
			return
		}
		body := make([]byte, size)
		if _, err := io.ReadFull(out, body); err != nil {
			return
		}
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			reply
		}
		if json.Unmarshal(body, &m) != nil {
			return
		}
		c.heard.Store(time.Now().UnixNano())
		if m.Method != "" { // its own questions need no answer: nothing that asks them is switched on
			c.notify(m.Method, m.Params)

			continue
		}
		id, _ := strconv.Atoi(string(m.ID))
		c.mu.Lock()
		to := c.waiting[id]
		delete(c.waiting, id)
		c.mu.Unlock()
		if to != nil {
			to <- m.reply
		}
	}
}

func (c *rpc) send(message map[string]any) error {
	message["jsonrpc"] = "2.0"
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("write a message: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// One that does not read would hold up everybody, and the app when it quits.
	stuck := time.AfterFunc(2*time.Second, func() { _ = c.in.Close() })
	defer stuck.Stop()
	if _, err := fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(body), body); err != nil {
		return fmt.Errorf("send a message: %w", err)
	}

	return nil
}

func (c *rpc) tell(method string, params any) error {
	return c.send(map[string]any{"method": method, "params": params})
}

func (c *rpc) ask(ctx context.Context, method string, params, result any) error {
	answer := make(chan reply, 1)
	c.mu.Lock()
	c.last++
	id := c.last
	c.waiting[id] = answer
	c.mu.Unlock()
	if err := c.send(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case r := <-answer:
		if r.Error != nil {
			return errors.New(r.Error.Message)
		}

		return json.Unmarshal(r.Result, result) //nolint:wrapcheck // nobody reads it
	case <-c.done:
		return errGone
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
		_ = c.tell("$/cancelRequest", map[string]any{"id": id})

		return ctx.Err() //nolint:wrapcheck // the caller's own
	}
}
