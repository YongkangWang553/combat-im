package model

import "time"

const (
	ChatTypeSingle = 1 // 单聊
	ChatTypeGroup  = 2 // 群聊
)

const (
	ContentTypeText  = 1 // 文本消息
	ContentTypeImage = 2 // 图片消息
	ContentTypeFile  = 3 // 文件消息
)

const (
	MsgStatusNormal  = 1 // 正常消息
	MsgStatusRevoked = 2 // 撤回消息
)

type Message struct {
	MsgID       string    `json:"msg_id"       bson:"msg_id"`
	FromUID     int64     `json:"from_uid"     bson:"from_uid"`
	ToID        int64     `json:"to_id"        bson:"to_id"`
	ChatType    int       `json:"chat_type"    bson:"chat_type"`
	ContentType int       `json:"content_type" bson:"content_type"`
	Content     string    `json:"content"      bson:"content"`
	Seq         int64     `json:"seq"          bson:"seq"`
	Status      int       `json:"status"       bson:"status"`
	CreatedAt   time.Time `json:"created_at"   bson:"created_at"`
}

type WSMessage struct {
	Cmd  int   `json:"cmd"`
	Seq  int64 `json:"seq"`
	Data any   `json:"data"`
}

const (
	CmdSendMsg = 1001 // C->S: send message
	CmdPushMsg = 1002 // S->C: push message
	CmdMsgRead = 1003 // C->S: mark read
	CmdMsgAck  = 1004 // S->C: message ACK
	CmdPing    = 9001 // C->S: heartbeat ping
	CmdPong    = 9002 // S->C: heartbeat pong
)

type SendMsgData struct {
	ClientMsgID string `json:"client_msg_id"`
	ToID        int64  `json:"to_id"`
	ChatType    int    `json:"chat_type"`
	ContentType int    `json:"content_type"`
	Content     string `json:"content"`
}

type PushMsgData struct {
	MsgID       string    `json:"msg_id"`
	FromUID     string    `json:"from_uid"`
	ToID        string    `json:"to_id"`
	ChatType    int       `json:"chat_type"`
	ContentType int       `json:"content_type"`
	Content     string    `json:"content"`
	Seq         int64     `json:"seq"`
	CreatedAt   time.Time `json:"created_at"`
}

type AckMsgData struct {
	ClientMsgID string `json:"client_msg_id"`
	MsgID       string `json:"msg_id"`
	Seq         int64  `json:"seq"`
}

type ReadMsgData struct {
	ToID     int64 `json:"to_id"`
	ChatType int   `json:"chat_type"`
	Seq      int64 `json:"seq"`
}

type ReadAckData struct {
	FromUID  string `json:"from_uid"`
	ToID     string `json:"to_id"`
	ChatType int    `json:"chat_type"`
	Seq      int64  `json:"seq"`
}
