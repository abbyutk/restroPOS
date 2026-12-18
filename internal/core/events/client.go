package events

import (
	"restro-pos/internal/core/logger"

	"github.com/gorilla/websocket"
)

type Client struct {
	Connection *websocket.Conn
	Send       chan []byte
	RoomID     string
}

func NewClient(connection *websocket.Conn, roomID string) *Client {
	return &Client{
		Connection: connection,
		Send:       make(chan []byte, 256),
		RoomID:     roomID,
	}
}

func (client *Client) WritePump() {
	defer client.Connection.Close()

	for message := range client.Send {
		messageWriteError := client.Connection.WriteMessage(websocket.TextMessage, message)

		if messageWriteError != nil {
			logger.Error("Error while writing message to ws connection :: ", messageWriteError)
			return
		}
	}
}
