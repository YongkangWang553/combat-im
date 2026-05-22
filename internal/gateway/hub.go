package gateway

import (
	"combat-im/internal/model"
	"combat-im/pkg/redis"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket" // github.com/gobwas/ws 高性能、底层控制强，适合网关、代理、大连接数场景
	"log"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

/*
两层ping机制：服务端靠协议层 ping 踢掉死连接，客户端靠应用层 ping 感知断线并重连。
1. 客户端代码主动发送ping消息，服务端回复pong消息，保持连接活跃。 如果前端没用收到pong消息会触发3s后自动重连
2. 服务端定时发送ping消息，浏览器自动回复pong消息，如果客户端在规定时间内没有回复pong，则服务端认为连接已断开。
*/

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096 // 4KB
)

type Client struct {
	UID  int64
	Conn *websocket.Conn
	Send chan []byte // 往前端发送数据的通道
	Hub  *Hub
	mu   sync.Mutex
}

func (c *Client) readPump() {
	defer func() {
		c.Conn.Close()        // 关闭连接
		c.Hub.unregister <- c // 从Hub中注销
		log.Printf("[√] 用户 %d 连接已关闭\n", c.UID)
	}()
	c.Conn.SetReadDeadline(time.Now().Add(pongWait)) // 对于一条消息60s还没读完就断开连接
	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			log.Println("[×] 读取消息失败：", err)
			break
		}
		var msg model.WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Println("[×] 消息格式错误：", err)
			continue
		}

		switch msg.Cmd {
		case model.CmdPing:
			c.handlePing()
		case model.CmdSendMsg, model.CmdMsgRead:
			// 发送到Hub的消息通道，由Hub负责路由和转发
			c.Hub.message <- &clientMessage{client: c, msg: message}
		default:
			log.Println("[×] 未知的消息类型：", msg.Cmd)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// 写关闭消息
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			fmt.Println("发送消息给用户", c.UID, "消息内容:", string(message))
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Println("[×] 发送消息失败：", err)
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handlePing() {
	data, _ := json.Marshal(model.WSMessage{Cmd: model.CmdPong})
	c.Send <- data
}

type clientMessage struct {
	client *Client
	msg    []byte
}

type Hub struct {
	clients     map[int64]*Client
	register    chan *Client
	unregister  chan *Client
	message     chan *clientMessage
	mu          sync.RWMutex
	closing     atomic.Bool
	shutdown    chan struct{}
	done        chan struct{}
	workerWg    sync.WaitGroup
	clientWg    sync.WaitGroup
	messageOnce sync.Once
}

var DefaultHub *Hub

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int64]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		message:    make(chan *clientMessage, 256),
		shutdown:   make(chan struct{}),
		done:       make(chan struct{}),
	}
}

func (h *Hub) Run() {
	for i := 0; i < 100; i++ {
		h.workerWg.Add(1)
		go func() {
			defer h.workerWg.Done()
			for cm := range h.message {
				routeToChat(cm.client.UID, cm.msg)
			}
		}()
	}
	defer close(h.done)
	for {
		select {
		case client := <-h.register:
			if h.closing.Load() {
				h.closeClient(client)
				continue
			}
			h.mu.Lock()
			h.clients[client.UID] = client
			h.mu.Unlock()

			ctx := context.Background()
			redis.RDB.Set(ctx, redis.RoutePrefix+strconv.FormatInt(client.UID, 10), "local", 0)
			log.Println("[√] 用户", client.UID, "已连接")

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UID]; ok {
				delete(h.clients, client.UID)
				close(client.Send)
			}
			h.mu.Unlock()

			ctx := context.Background()
			redis.RDB.Del(ctx, redis.RoutePrefix+strconv.FormatInt(client.UID, 10))
			log.Println("[√] 用户", client.UID, "已断开连接")

			//case cm := <-h.message:
			//	go routeToChat(cm.client.UID, cm.msg)
		case <-h.shutdown:
			return
		}
	}
}

func (h *Hub) PushToUser(uid int64, data []byte) bool {
	h.mu.RLock()
	client, ok := h.clients[uid]
	h.mu.RUnlock()
	if !ok {
		return false
	}

	select {
	case client.Send <- data:
		return true
	default:
		return false
	}
}

func (h *Hub) IsClosing() bool {
	return h.closing.Load()
}

func (h *Hub) Shutdown(ctx context.Context) error {
	if h.closing.Swap(true) {
		select {
		case <-h.done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for _, client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		h.closeClient(client)
	}

	clientDone := make(chan struct{})
	go func() {
		h.clientWg.Wait()
		close(clientDone)
	}()
	select {
	case <-clientDone:
	case <-ctx.Done():
		return ctx.Err()
	}

	h.messageOnce.Do(func() {
		close(h.message)
	})

	workerDone := make(chan struct{})
	go func() {
		h.workerWg.Wait()
		close(workerDone)
	}()
	select {
	case <-workerDone:
	case <-ctx.Done():
		return ctx.Err()
	}

	close(h.shutdown)

	select {
	case <-h.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *Hub) closeClient(client *Client) {
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.Conn != nil {
		client.Conn.Close()
	}
}

// routeToChat 路由到聊天模块
func routeToChat(uid int64, raw []byte) {
	HandleChatMessage(uid, raw)
}
