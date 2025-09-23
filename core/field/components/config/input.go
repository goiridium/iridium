package config

// Types
type InputType string

const (
	EmailInputType     InputType = "email"
	NumberInputType    InputType = "number"
	PasswordInputType  InputType = "password"
	TelephoneInputType InputType = "tel"
	TextInputType      InputType = "text"
	URLInputType       InputType = "url"
)

func (t InputType) String() string {
	return string(t)
}

// Modes
type InputMode string

const (
	NoneInputMode      InputMode = "none"
	TextInputMode      InputMode = "text"
	DecimalInputMode   InputMode = "decimal"
	NumericInputMode   InputMode = "numeric"
	TelephoneInputMode InputMode = "tel"
	SearchInputMode    InputMode = "search"
	EmailInputMode     InputMode = "email"
	URLInputMode       InputMode = "url"
)

func (m InputMode) String() string {
	return string(m)
}
