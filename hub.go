package main

type Message struct {
	ClientID string
	Text     string
}
type WSmessage struct {
	Text    string      `json:"text"`
	Headers interface{} `json:"HEADER"`
}
type Hub struct {
	clients map[*Client]bool

	broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan *Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {

}
