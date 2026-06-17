package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/mgiks/gether/shared/models"
)

type wsMsg struct {
	Type msgType         `json:"type"`
	Data json.RawMessage `json:"data"`
}

type msgType string

const (
	setYTvideoEvent   = "set_yt_video"
	playYTvideoEvent  = "play_video"
	pauseYTvideoEvent = "pause_video"
)

type setYTlinkEventData struct {
	Link string `json:"link"`
}

func handleRoomWebsocket(arMngr *activeRoomManager, w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomID")
	if roomID == "" {
		http.Error(w, "no 'roomID' path value provided", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("userID")
	if userID == "" {
		http.Error(w, "no 'userID' query parameter provided", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(roomServiceURL + "/rooms/" + roomID)
	if err != nil {
		log.Printf("handleRoomWebsocket: failed to make a request to room service: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	status := resp.StatusCode
	if status != http.StatusOK {
		log.Printf("handleRoomWebsocket: failed to find a room:")
		http.Error(w, "failed to find a room", status)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("handleRoomWebsocket: failed to read body: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var room models.Room
	if err := json.Unmarshal(body, &room); err != nil {
		log.Printf("handleRoomWebsocket: failed to unmarshal json: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	ar, err := arMngr.getRoomByID(room.ID)
	if err != nil {
		ar = arMngr.createRoom(room.ID)
	}

	userIDasUint, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		http.Error(w, "'roomID' path value is not a non-zero integer", http.StatusBadRequest)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		log.Printf("failed to establish ws conn: %v\n", err)
		return
	}

	defer conn.CloseNow()

	if room.OwnerID == userIDasUint {
		ar.SetOwnerConn(conn)
	} else {
		ar.AppendViewerConn(conn)
	}

	ctx := context.Background()

	ytLinkData, err := json.Marshal(setYTlinkEventData{
		Link: ar.ytVideoLink,
	})

	if err != nil {
		fmt.Printf("handleRoomWebsocket: failed to marshal yt link data: %v\n", err)
		return
	}

	ytLinkMsg := wsMsg{
		Type: "set_yt_video",
		Data: ytLinkData,
	}

	fmt.Println("new connection!")

	ytLinkMsgAsJson, err := json.Marshal(ytLinkMsg)

	if err != nil {
		fmt.Printf("handleRoomWebsocket: failed to marshal yt link msg: %v\n", err)
		return
	}

	if err := conn.Write(ctx, websocket.MessageText, ytLinkMsgAsJson); err != nil {
		fmt.Printf("handleRoomWebsocket: failed to write a message to ws connection: %v\n", err)
		return
	}

	fmt.Println("initial youtube message link sent!")

	for {
		_, msg, err := conn.Read(ctx)
		if err != nil {
			log.Printf("handleRoomWebsocket: failed to read a message from ws connection: %v\n", err)
			break
		}

		var payload wsMsg
		if err := json.Unmarshal(msg, &payload); err != nil {
			log.Printf("handleRoomWebsocket: failed to unmarshal payload: %v\n", err)
			continue
		}

		switch payload.Type {
		case setYTvideoEvent:
			var data setYTlinkEventData

			if err := json.Unmarshal(payload.Data, &data); err != nil {
				log.Printf("handleRoomWebsocket: failed to payload data: %v\n", err)
				continue
			}

			ar.setYTvideoLink(data.Link, msg)

		case playYTvideoEvent, pauseYTvideoEvent:
			ar.sendToAllViewers(msg)
		}

		log.Println(string(msg))
	}
}
