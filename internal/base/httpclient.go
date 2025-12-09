package base

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// HTTPClient HTTP客户端结构
type HTTPClient struct {
	client *http.Client
}

// HTTPConfig HTTP客户端配置
type HTTPConfig struct {
	Timeout time.Duration
}

// NewHTTPClient 创建一个新的HTTP客户端
func NewHTTPClient(config HTTPConfig) *HTTPClient {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	
	return &HTTPClient{
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Get 发送GET请求
func (hc *HTTPClient) Get(url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// Post 发送POST请求
func (hc *HTTPClient) Post(url string, headers map[string]string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// PostJSON 发送JSON POST请求
func (hc *HTTPClient) PostJSON(url string, headers map[string]string, data interface{}) (*http.Response, error) {
	// 序列化JSON数据
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	// 设置默认Content-Type
	if headers == nil {
		headers = make(map[string]string)
	}
	if _, exists := headers["Content-Type"]; !exists {
		headers["Content-Type"] = "application/json"
	}
	
	// 创建请求body
	body := bytes.NewBuffer(jsonData)
	
	return hc.Post(url, headers, body)
}

// Put 发送PUT请求
func (hc *HTTPClient) Put(url string, headers map[string]string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest("PUT", url, body)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// PutJSON 发送JSON PUT请求
func (hc *HTTPClient) PutJSON(url string, headers map[string]string, data interface{}) (*http.Response, error) {
	// 序列化JSON数据
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	// 设置默认Content-Type
	if headers == nil {
		headers = make(map[string]string)
	}
	if _, exists := headers["Content-Type"]; !exists {
		headers["Content-Type"] = "application/json"
	}
	
	// 创建请求body
	body := bytes.NewBuffer(jsonData)
	
	return hc.Put(url, headers, body)
}

// Delete 发送DELETE请求
func (hc *HTTPClient) Delete(url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// Do 发送自定义HTTP请求
func (hc *HTTPClient) Do(req *http.Request) (*http.Response, error) {
	return hc.client.Do(req)
}

// GetWithContext 发送带上下文的GET请求
func (hc *HTTPClient) GetWithContext(ctx context.Context, url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// PostWithContext 发送带上下文的POST请求
func (hc *HTTPClient) PostWithContext(ctx context.Context, url string, headers map[string]string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return nil, err
	}
	
	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return hc.client.Do(req)
}

// GetJSON 发送GET请求并解析JSON响应
func (hc *HTTPClient) GetJSON(url string, headers map[string]string, result interface{}) error {
	resp, err := hc.Get(url, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	return json.NewDecoder(resp.Body).Decode(result)
}

// PostJSONWithResponse 发送JSON POST请求并解析JSON响应
func (hc *HTTPClient) PostJSONWithResponse(url string, headers map[string]string, requestData interface{}, responseData interface{}) error {
	resp, err := hc.PostJSON(url, headers, requestData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	// 检查HTTP状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return &HTTPError{
			StatusCode: resp.StatusCode,
			Message:    string(body),
		}
	}
	
	return json.NewDecoder(resp.Body).Decode(responseData)
}

// HTTPError HTTP错误结构
type HTTPError struct {
	StatusCode int
	Message    string
}

// Error 实现error接口
func (e *HTTPError) Error() string {
	return e.Message
}