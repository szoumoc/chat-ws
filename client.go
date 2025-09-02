package main

import "net/http"

type Client struct {
	hub *Hub
}

func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {

}
