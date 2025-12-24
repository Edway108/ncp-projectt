package tcp

import (
	"encoding/json"
	"net"
)

type Client struct {
	Conn      net.Conn
	UserID    string
	SessionID string
	SendChan  chan Message
}

func NewClient(conn net.Conn) *Client {
	return &Client{
		Conn:     conn,
		SendChan: make(chan Message, 8),
	}
}

func (c *Client) Send(msg Message) {
	c.SendChan <- msg
}

func (c *Client) WriteLoop() {
	encoder := json.NewEncoder(c.Conn)
	for msg := range c.SendChan {
		_ = encoder.Encode(msg)
	}
}
