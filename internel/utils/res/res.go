package res

type Response struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status_code"`
	Data       any    `json:"data"`
}

type Res interface {
	Success(message string, statusCode int, data any) *Response
	Error(message string, statusCode int) *Response
}

type res struct {
}

func NewRes() Res {
	return &res{}
}

func (r *res) Success(message string, statusCode int, data any) *Response {
	return &Response{
		Message:    message,
		StatusCode: statusCode,
		Data:       data,
	}
}

func (r *res) Error(message string, statusCode int) *Response {
	return &Response{
		Message:    message,
		StatusCode: statusCode,
	}
}
