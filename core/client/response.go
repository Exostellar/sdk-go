package client

import (
	"encoding/json"

	"github.com/go-resty/resty/v2"
	"gitlab.com/l3178/sdk-go/core/errors"
)

type Response[T any] struct {
	Payload []byte
	Value   T
	Error   *errors.Error
}

func NewResponse[T any](res *resty.Response, err *errors.Error) Response[T] {
	if err != nil {
		return ErrorResponse[T](err)
	}

	payload := res.Body()

	var resp Response[T]
	resp.Payload = payload

	err2 := json.Unmarshal(payload, &resp.Value)
	if err2 != nil {
		resp.Error = &errors.Error{Message: err2.Error()}
	}

	return resp
}

func NewLocalResponse[T any](res T, err *errors.Error) Response[T] {
	if err != nil {
		return ErrorResponse[T](err)
	}

	var resp Response[T]
	resp.Value = res

	payload, _ := json.Marshal(res)

	resp.Payload = payload

	return resp
}

func ErrorResponse[T any](err *errors.Error) Response[T] {

	return Response[T]{
		Error: err,
	}

}
