package base

import (
	"log"
	"time"
)

// WSService 示例服务，演示如何使用WebSocket客户端
type WSService struct {
	wsClient *WSClient
}

// NewWSService 创建WebSocket服务实例
func NewWSService() *WSService {
	config := WSConfig{
		URL: "ws://localhost:8080/ws",
	}
	
	client := NewWSClient(config)
	
	// 设置消息处理回调
	client.OnMessage(func(message []byte) {
		log.Printf("Received message: %s", string(message))
	})
	
	// 设置错误处理回调
	client.OnError(func(err error) {
		log.Printf("WebSocket error: %v", err)
	})
	
	// 设置关闭回调
	client.OnClose(func() {
		log.Println("WebSocket connection closed")
	})
	
	return &WSService{
		wsClient: client,
	}
}

// Start 启动WebSocket服务
func (s *WSService) Start() error {
	err := s.wsClient.Connect()
	if err != nil {
		return err
	}
	
	// 发送一条测试消息
	err = s.wsClient.SendJSON(map[string]interface{}{
		"type": "hello",
		"data": "Hello WebSocket!",
	})
	if err != nil {
		log.Printf("Send message error: %v", err)
	}
	
	return nil
}

// Stop 停止WebSocket服务
func (s *WSService) Stop() {
	s.wsClient.Close()
}

// HTTPService 示例服务，演示如何使用HTTP客户端
type HTTPService struct {
	httpClient *HTTPClient
}

// NewHTTPService 创建HTTP服务实例
func NewHTTPService() *HTTPService {
	config := HTTPConfig{
		Timeout: 10 * time.Second,
	}
	
	client := NewHTTPClient(config)
	
	return &HTTPService{
		httpClient: client,
	}
}

// GetData 获取数据示例
func (s *HTTPService) GetData(url string) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	
	headers := map[string]string{
		"Accept": "application/json",
	}
	
	err := s.httpClient.GetJSON(url, headers, &result)
	if err != nil {
		return nil, err
	}
	
	return result, nil
}

// PostData 发送数据示例
func (s *HTTPService) PostData(url string, data map[string]interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	
	headers := map[string]string{
		"Content-Type": "application/json",
	}
	
	err := s.httpClient.PostJSONWithResponse(url, headers, data, &result)
	if err != nil {
		return nil, err
	}
	
	return result, nil
}