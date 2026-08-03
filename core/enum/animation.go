package enum

// AnimationMode controls the amount of motion used by Iridium's UI.
// User preferences exposed through prefers-reduced-motion always take
// precedence over the configured mode.
type AnimationMode string

const (
	AnimationModeFull    AnimationMode = "full"
	AnimationModeReduced AnimationMode = "reduced"
	AnimationModeNone    AnimationMode = "none"
)

func (m AnimationMode) String() string {
	return string(m)
}

func (m AnimationMode) IsValid() bool {
	switch m {
	case AnimationModeFull, AnimationModeReduced, AnimationModeNone:
		return true
	default:
		return false
	}
}
