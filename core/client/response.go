package client

import (
	"encoding/json"

	"github.com/go-resty/resty/v2"
)

type Response[T any] struct {
	Payload []byte
	Value   T
	Error   *Error
}

func NewResponse[T any](res *resty.Response, err *Error) Response[T] {
	if err != nil {
		return ErrorResponse[T](err)
	}

	payload := res.Body()

	var resp Response[T]
	resp.Payload = payload

	err2 := json.Unmarshal(payload, &resp.Value)
	if err2 != nil {
		resp.Error = &Error{Message: err2.Error()}
	}

	return resp
}

func NewLocalResponse[T any](res T, err *Error) Response[T] {
	if err != nil {
		return ErrorResponse[T](err)
	}

	var resp Response[T]
	resp.Value = res

	payload, _ := json.Marshal(res)

	resp.Payload = payload

	return resp
}

type Error struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e Error) Error() string {
	return e.Message
}

func ErrorResponse[T any](err *Error) Response[T] {

	return Response[T]{
		Error: err,
	}

}
