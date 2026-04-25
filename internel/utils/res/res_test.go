package res

import "testing"

func TestSuccessResponseDataString(t *testing.T) {
	message := "Success"
	statusCode := 200
	data := "This is a test data string"

	response := NewRes()

	successResponse := response.Success(message, statusCode, data)

	if successResponse.Message != message {
		t.Errorf("SuccessResponse.Message = %v, want %v", successResponse.Message, message)
	}
	if successResponse.StatusCode != statusCode {
		t.Errorf("SuccessResponse.StatusCode = %v, want %v", successResponse.StatusCode, statusCode)
	}
	if successResponse.Data != data {
		t.Errorf("SuccessResponse.Data = %v, want %v", successResponse.Data, data)
	}
}

func TestErrorResponse(t *testing.T) {

	message := "Error"
	statusCode := 500

	response := NewRes()

	errorResponse := response.Error(message, statusCode)

	if errorResponse.Message != message {
		t.Errorf("ErrorResponse.Message = %v, want %v", errorResponse.Message, message)
	}
	if errorResponse.StatusCode != statusCode {
		t.Errorf("ErrorResponse.StatusCode = %v, want %v", errorResponse.StatusCode, statusCode)
	}
	if errorResponse.Data != nil {
		t.Errorf("ErrorResponse.Data = %v, want %v", errorResponse.Data, nil)
	}

}
