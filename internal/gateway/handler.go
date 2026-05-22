package gateway

import (
	"combat-im/internal/chat"
	"combat-im/internal/model"
	myjwt "combat-im/pkg/jwt"
	"combat-im/pkg/redis"
	"context"
	"encoding/json"
	goredis "github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"strconv"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWS(w http.ResponseWriter, r *http.Request) {
	if DefaultHub == nil || DefaultHub.IsClosing() {
		http.Error(w, "server shutting down", http.StatusServiceUnavailable)
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "token required", http.StatusUnauthorized)
		return
	}

	claims, err := myjwt.ParseToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	ctx := context.Background()
	sessionKey := redis.SessionPrefix + strconv.FormatInt(claims.UserID, 10) // session 是当前用户的唯一标识，格式是 session:用户ID 内容是当前用户的token值
	sessionToken, err := redis.RDB.Get(ctx, sessionKey).Result()
	if err != nil || sessionToken != token {
		http.Error(w, "session expired", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	client := &Client{
		UID:  claims.UserID,
		Conn: conn,
		Send: make(chan []byte, 256),
		Hub:  DefaultHub,
	}

	DefaultHub.register <- client

	DefaultHub.clientWg.Add(2)
	go func() {
		defer DefaultHub.clientWg.Done()
		client.writePump()
	}()
	go func() {
		defer DefaultHub.clientWg.Done()
		client.readPump()
	}()
}

func HandleChatMessage(fromUID int64, raw []byte) {
	var wsMsg model.WSMessage
	if err := json.Unmarshal(raw, &wsMsg); err != nil {
		log.Printf("[×] 消息格式错误：%v\n", err)
		return
	}

	switch wsMsg.Cmd {
	case model.CmdSendMsg:
		// 把ws消息结构体中的data转换为内部流通的sendDataInternal消息结构体
		sendData, err := parseSendData(wsMsg.Data)
		if err != nil {
			log.Printf("[×] 消息内容格式错误：%v\n", err)
			return
		}

		log.Printf("[√] 收到用户 %d 发送给用户 %d 的消息，消息类型是 %d\n", fromUID, sendData.ToID.Int64(), sendData.ContentType)

		msg := chat.ProcessMessage(fromUID, sendData.ClientMsgID, sendData.ToID.Int64(), sendData.ChatType, sendData.ContentType, sendData.Content)
		if msg == nil {
			log.Printf("[×] 消息处理失败，消息ID：%s\n", sendData.ClientMsgID)
			return
		}

		// 发送 ACK 回执给发送方，告知服务端 msg_id 和 seq
		ackData := model.AckMsgData{
			ClientMsgID: sendData.ClientMsgID,
			MsgID:       msg.MsgID,
			Seq:         msg.Seq,
		}
		wsAck := model.WSMessage{
			Cmd:  model.CmdMsgAck,
			Seq:  msg.Seq,
			Data: ackData,
		}
		ackBytes, _ := json.Marshal(wsAck)
		DefaultHub.PushToUser(fromUID, ackBytes)
	case model.CmdMsgRead:
		readData, err := parseReadData(wsMsg.Data)
		if err != nil {
			log.Printf("[×] 已读回执格式错误：%v\n", err)
			return
		}
		handleReadReceipt(fromUID, readData)
	default:
		log.Printf("[×] 未知的消息命令：%d\n", wsMsg.Cmd)
	}
}

type sendDataInternal struct {
	ClientMsgID string      `json:"client_msg_id"`
	ToID        int64String `json:"to_id"`
	ChatType    int         `json:"chat_type"`
	ContentType int         `json:"content_type"`
	Content     string      `json:"content"`
}

type readDataInternal struct {
	ToID     int64String `json:"to_id"`
	ChatType int         `json:"chat_type"`
	Seq      int64       `json:"seq"`
}

type int64String int64

func (v *int64String) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*v = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s == "" {
			*v = 0
			return nil
		}
		parsed, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		*v = int64String(parsed)
		return nil
	}
	var parsed int64
	if err := json.Unmarshal(b, &parsed); err != nil {
		return err
	}
	*v = int64String(parsed)
	return nil
}

func (v int64String) Int64() int64 {
	return int64(v)
}

func parseSendData(data any) (*sendDataInternal, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var s sendDataInternal
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func parseReadData(data any) (*readDataInternal, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var s readDataInternal
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func handleReadReceipt(fromUID int64, readData *readDataInternal) {
	if readData == nil {
		return
	}
	if readData.ChatType != model.ChatTypeSingle {
		return
	}
	toID := readData.ToID.Int64()
	if toID <= 0 || readData.Seq <= 0 {
		return
	}
	key := readSeqKey(readData.ChatType, fromUID, toID)
	ctx := context.Background()
	cur, err := redis.RDB.Get(ctx, key).Int64()
	if err != nil && err != goredis.Nil {
		log.Printf("[×] 获取已读序列号失败：%v\n", err)
		return
	}
	if readData.Seq <= cur {
		return
	}
	if err := redis.RDB.Set(ctx, key, readData.Seq, 0).Err(); err != nil {
		log.Printf("[×] 设置已读序列号失败：%v\n", err)
		return
	}
	ackData := model.ReadAckData{
		FromUID:  strconv.FormatInt(fromUID, 10),
		ToID:     strconv.FormatInt(toID, 10),
		ChatType: readData.ChatType,
		Seq:      readData.Seq,
	}
	wsAck := model.WSMessage{
		Cmd:  model.CmdMsgRead,
		Seq:  readData.Seq,
		Data: ackData,
	}
	ackBytes, _ := json.Marshal(wsAck)
	DefaultHub.PushToUser(toID, ackBytes)
}

func readSeqKey(chatType int, fromUID int64, toID int64) string {
	prefix := "single"
	if chatType == model.ChatTypeGroup {
		prefix = "group"
	}
	return redis.ReadSeqPrefix + prefix + ":" + strconv.FormatInt(fromUID, 10) + ":" + strconv.FormatInt(toID, 10)
}
