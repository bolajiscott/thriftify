package utils

import "golang.org/x/crypto/bcrypt"

type HttpResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}
type AppError struct {
	Code    int
	Message string
	Data    interface{}
}

func NewAppError(code int, message string, data interface{}) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

func (e *AppError) Error() string {
	return e.Message
}

func HashString(str string, cost int) (string, error) {
	hashedByte, err := bcrypt.GenerateFromPassword([]byte(str), cost)
	if err != nil {
		return "", err
	}

	return string(hashedByte), nil
}

func CompareHashMatchString(hash, compareStr string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(compareStr))
	return err == nil
}
