package constants

import "math"

const (
	TextType        string  = "text"
	TextNumericStep float64 = 0.01
	// TextMaxLength and TextMinLength are the default length limits of a text
	// input: 0, none.
	TextMaxLength int     = 0
	TextMinLength int     = 0
	TextMinValue  float64 = -math.MaxFloat64
	TextMaxValue  float64 = math.MaxFloat64
)
