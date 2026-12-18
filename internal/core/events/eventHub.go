package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

type EventHub struct {
	ClientMap map[string]map[*Client]bool
	Mutex     sync.RWMutex
}

var (
	HubInstance *EventHub
	once        sync.Once
)

func InitAppEventHub() {
	once.Do(func() {
		HubInstance = &EventHub{
			ClientMap: make(map[string]map[*Client]bool),
		}
	})
}

func (eventHub *EventHub) Register(client *Client) {
	eventHub.Mutex.Lock()
	defer eventHub.Mutex.Unlock()
	if eventHub.ClientMap[client.RoomID] == nil {
		eventHub.ClientMap[client.RoomID] = make(map[*Client]bool)
	}
	eventHub.ClientMap[client.RoomID][client] = true
}

func (eventHub *EventHub) Remove(client *Client) {
	eventHub.Mutex.Lock()
	defer eventHub.Mutex.Unlock()
	if clientList := eventHub.ClientMap[client.RoomID]; clientList != nil {
		if clientList[client] {
			delete(clientList, client)
			close(client.Send)
		}
		if len(clientList) == 0 {
			delete(eventHub.ClientMap, client.RoomID)
		}
	}
}

func (eventHub *EventHub) Publish(entityId string, role string, event Event) error {
	message, messageError := json.Marshal(event)
	if messageError != nil {
		return errors.New("Unable to parse event data.")
	}
	HubInstance.Mutex.RLock()
	defer HubInstance.Mutex.RUnlock()

	clientMapKey := fmt.Sprintf("%s#%s", role, entityId)

	for clientObject := range HubInstance.ClientMap[clientMapKey] {
		select {
		case clientObject.Send <- message:
		default:
		}
	}
	return nil
}
