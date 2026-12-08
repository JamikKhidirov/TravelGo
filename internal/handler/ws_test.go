package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func readUntilType(t *testing.T, conn *websocket.Conn, want string, timeout time.Duration) WSMessage {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	for {
		var msg WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			t.Fatalf("read %q: %v", want, err)
		}
		if msg.Type == want {
			return msg
		}
	}
}

func TestWebSocketSnapshotAndLocation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := NewWSHub()
	go hub.Run()

	r := gin.New()
	r.GET("/ws", func(c *gin.Context) { hub.HandleWS(c.Writer, c.Request) })
	srv := httptest.NewServer(r)
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?room=global&user_id=u-1&name=Tester"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	snapshot := readUntilType(t, conn, "snapshot", 3*time.Second)
	if snapshot.Room != "global" {
		t.Fatalf("room = %q, want global", snapshot.Room)
	}
	payload, _ := json.Marshal(snapshot.Payload)
	if !strings.Contains(string(payload), "u-1") {
		t.Fatalf("snapshot payload missing user: %s", payload)
	}

	if err := conn.WriteJSON(WSMessage{
		Type:     "location",
		Location: GeoLocation{Lat: 55.7558, Lng: 37.6173, Accuracy: 10},
	}); err != nil {
		t.Fatalf("write location: %v", err)
	}

	location := readUntilType(t, conn, "location", 3*time.Second)
	if location.UserID != "u-1" || location.Name != "Tester" {
		t.Fatalf("location sender = %s/%s", location.UserID, location.Name)
	}
	if location.Location.Lat != 55.7558 || location.Location.Lng != 37.6173 {
		t.Fatalf("location = %+v", location.Location)
	}
}
