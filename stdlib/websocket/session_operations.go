package websocket

import (
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

type (
	sessionOperation func(*Session, *websocket.Conn, RawJSONMessage)

	SetAuthTokenArgs struct {
		Token string `json:"token"`
	}

	SetAuthTokenResponse struct {
		TokenSet bool `json:"token_set"`
	}
)

func setSessionAuthToken(session *Session, conn *websocket.Conn, msg RawJSONMessage) {
	if len(msg.Args) == 0 {
		writeError(conn, msg.RequestID, fmt.Errorf("%s: token arg expected", msg.Op))
		return
	}

	var input SetAuthTokenArgs
	if err := json.Unmarshal(msg.Args, &input); err != nil {
		writeError(conn, msg.RequestID, err)
		return
	}

	session.SetAuthToken(input.Token)
	writeSetAuthTokenResponse(conn, msg.Op, true)
}

func unsetSessionAuthToken(session *Session, conn *websocket.Conn, msg RawJSONMessage) {
	session.SetAuthToken("")
	writeSetAuthTokenResponse(conn, msg.Op, false)
}

func writeSetAuthTokenResponse(conn *websocket.Conn, op string, set bool) {
	var message JSONMessage[SetAuthTokenResponse]
	message.Op = op
	message.Args = SetAuthTokenResponse{TokenSet: set}

	_ = conn.WriteJSON(message)
}
