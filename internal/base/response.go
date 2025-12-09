package base

import (
	"encoding/json"
	"net/http"
)

// Response 通用响应结构
type Response struct {
	Code int         `json:"code"`           // 状态码，0 表示成功
	Msg  string      `json:"msg"`            // 返回信息
	Data interface{} `json:"data,omitempty"` // 返回数据，可选
}

// JSON 返回 JSON 响应
func JSON(w http.ResponseWriter, code int, msg string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	resp := Response{
		Code: code,
		Msg:  msg,
		Data: data,
	}
	_ = json.NewEncoder(w).Encode(resp)
}

// Success 快捷返回成功响应
func Success(w http.ResponseWriter, data any) {
	JSON(w, 0, "success", data)
}

// Fail 快捷返回失败响应
func Fail(w http.ResponseWriter, msg string, code ...int) {
	c := 1 // 默认失败码
	if len(code) > 0 {
		c = code[0]
	}
	JSON(w, c, msg, nil)
}