package base

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSClient WebSocket客户端结构
type WSClient struct {
	conn       *websocket.Conn
	url        string
	headers    http.Header
	sendChan   chan []byte
	recvChan   chan []byte
	closeChan  chan struct{}
	isClosed   bool
	mu         sync.Mutex
	onMessage  func(message []byte)
	onError    func(err error)
	onClose    func()
}

// WSConfig WebSocket客户端配置
type WSConfig struct {
	URL      string
	Headers  http.Header
	Timeout  time.Duration
}

// NewWSClient 创建一个新的WebSocket客户端
func NewWSClient(config WSConfig) *WSClient {
	if config.Headers == nil {
		config.Headers = make(http.Header)
	}
	
	client := &WSClient{
		url:       config.URL,
		headers:   config.Headers,
		sendChan:  make(chan []byte, 100),
		recvChan:  make(chan []byte, 100),
		closeChan: make(chan struct{}),
		isClosed:  true,
	}
	
	return client
}

// Connect 连接到WebSocket服务器
func (ws *WSClient) Connect() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	
	if !ws.isClosed {
		return errors.New("websocket client is already connected")
	}
	
	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
	}
	
	conn, _, err := dialer.Dial(ws.url, ws.headers)
	if err != nil {
		return err
	}
	
	ws.conn = conn
	ws.isClosed = false
	
	// 启动读写goroutine
	go ws.readLoop()
	go ws.writeLoop()
	
	return nil
}

// Send 发送消息
func (ws *WSClient) Send(message []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	
	if ws.isClosed {
		return errors.New("websocket connection is closed")
	}
	
	select {
	case ws.sendChan <- message:
		return nil
	case <-time.After(5 * time.Second):
		return errors.New("send message timeout")
	}
}

// SendJSON 发送JSON消息
func (ws *WSClient) SendJSON(data interface{}) error {
	message, err := json.Marshal(data)
	if err != nil {
		return err
	}
	
	return ws.Send(message)
}

// OnMessage 设置接收消息回调函数
func (ws *WSClient) OnMessage(handler func(message []byte)) {
	ws.onMessage = handler
}

// OnError 设置错误回调函数
func (ws *WSClient) OnError(handler func(err error)) {
	ws.onError = handler
}

// OnClose 设置关闭回调函数
func (ws *WSClient) OnClose(handler func()) {
	ws.onClose = handler
}

// Close 关闭连接
func (ws *WSClient) Close() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	
	if ws.isClosed {
		return nil
	}
	
	ws.isClosed = true
	close(ws.closeChan)
	
	if ws.conn != nil {
		err := ws.conn.Close()
		if err != nil && ws.onError != nil {
			ws.onError(err)
		}
	}
	
	if ws.onClose != nil {
		ws.onClose()
	}
	
	return nil
}

// IsConnected 检查是否已连接
func (ws *WSClient) IsConnected() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return !ws.isClosed
}

// readLoop 读取消息循环
func (ws *WSClient) readLoop() {
	defer func() {
		ws.Close()
	}()
	
	for {
		select {
		case <-ws.closeChan:
			return
		default:
			// 设置读取超时
			ws.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
			
			_, message, err := ws.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("websocket read error: %v", err)
				}
				
				if ws.onError != nil {
					ws.onError(err)
				}
				return
			}
			
			// 将接收到的消息传递给接收通道或回调函数
			if ws.onMessage != nil {
				ws.onMessage(message)
			} else {
				select {
				case ws.recvChan <- message:
				case <-time.After(1 * time.Second):
					log.Println("receive channel is full, drop message")
				}
			}
		}
	}
}

// writeLoop 写入消息循环
func (ws *WSClient) writeLoop() {
	defer func() {
		ws.Close()
	}()
	
	for {
		select {
		case <-ws.closeChan:
			return
		case message := <-ws.sendChan:
			ws.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := ws.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				if ws.onError != nil {
					ws.onError(err)
				}
				return
			}
		}
	}
}