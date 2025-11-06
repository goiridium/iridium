package auth

import "fmt"

// Response represents the result of an authorization check
type Response struct {
	Allowed bool
	Message string
	Code    string // Optional error code for programmatic handling
}

// Allow creates a successful authorization response
func Allow(message ...string) Response {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return Response{
		Allowed: true,
		Message: msg,
	}
}

// Deny creates a denied authorization response
func Deny(message string, code ...string) Response {
	errorCode := ""
	if len(code) > 0 {
		errorCode = code[0]
	}
	return Response{
		Allowed: false,
		Message: message,
		Code:    errorCode,
	}
}

// Error returns the response as an error if denied, nil if allowed
func (r Response) Error() error {
	if r.Allowed {
		return nil
	}
	if r.Message != "" {
		return fmt.Errorf("%s", r.Message)
	}
	return fmt.Errorf("access denied")
}

// String returns a string representation of the response
func (r Response) String() string {
	if r.Allowed {
		if r.Message != "" {
			return fmt.Sprintf("Allowed: %s", r.Message)
		}
		return "Allowed"
	}
	if r.Message != "" {
		if r.Code != "" {
			return fmt.Sprintf("Denied [%s]: %s", r.Code, r.Message)
		}
		return fmt.Sprintf("Denied: %s", r.Message)
	}
	return "Denied"
}

// WithMessage returns a new response with a custom message
func (r Response) WithMessage(message string) Response {
	return Response{
		Allowed: r.Allowed,
		Message: message,
		Code:    r.Code,
	}
}

// WithCode returns a new response with a custom error code
func (r Response) WithCode(code string) Response {
	return Response{
		Allowed: r.Allowed,
		Message: r.Message,
		Code:    code,
	}
}
