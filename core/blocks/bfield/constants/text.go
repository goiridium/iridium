package constants

import "math"

const (
	TextType        string  = "text"
	TextNumericStep float64 = 0.01
	TextMaxLength   int     = 100
	TextMinLength   int     = 0
	TextMinValue    float64 = -math.MaxFloat64
	TextMaxValue    float64 = math.MaxFloat64
)
