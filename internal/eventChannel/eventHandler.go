package eventChannel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/logger"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var webSocketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,

	CheckOrigin: func(request *http.Request) bool {
		return true
	},
}

func handleAdminEvents(authorizationFieldValue string, restaurantId string, event events.Event) {
	//step 1 : Get userId from authToken
}

func HandleEvent(context *gin.Context) {
	connection, connectionError := webSocketUpgrader.Upgrade(context.Writer, context.Request, nil)
	if connectionError != nil {
		logger.Error("Error upgrading request to websocket. Error :: ", connectionError)
		return
	}
	defer connection.Close()
	eventType := context.Query("type")
	sessionID := context.Query("session_id")
	restaurantID := context.Query("restaurant_id")

	var clientMapKey string
	if eventType == config.Restaurant {
		clientMapKey = fmt.Sprintf("%s#%s", config.Restaurant, restaurantID)
	}
	if sessionID == config.Session {
		clientMapKey = fmt.Sprintf("%s#%s", config.Session, sessionID)
	}
	if clientMapKey == "" {
		logger.Error("Unable to retrive connection ID  :: eventType : ", eventType, "||sesionId : ", sessionID, "|| restroId :", restaurantID)
		return
	}

	clientObject := events.NewClient(connection, clientMapKey)
	eventHubInstance := events.HubInstance
	eventHubInstance.Register(clientObject)
	go clientObject.WritePump()

	defer func() {
		eventHubInstance.Remove(clientObject)
		connection.Close()
	}()

	for {
		_, message, messageReadError := connection.ReadMessage()
		if messageReadError != nil {
			logger.Error("Error Reading message. Error :: ", messageReadError)
			break
		}
		var event events.Event
		if eventParseError := json.Unmarshal(message, &event); eventParseError != nil {
			logger.Error("Error parsing event. Error :: ", eventParseError)
			continue
		}

		// authToken, isAuthFieldExists := event.Payload["Authorization"].(string)

		// if isAuthFieldExists{

		// }

	}
}
