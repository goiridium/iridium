package translations

var En = map[string]string{
	/* Validation */
	"validation.accepted":        "Must be accepted",
	"validation.required":        "Required",
	"validation.email":           "Invalid email",
	"validation.url":             "Invalid URL",
	"validation.min":             "Too short",
	"validation.max":             "Too long",
	"validation.alpha":           "Only letters",
	"validation.alpha_dash":      "Only letters, dashes and underscores",
	"validation.alpha_num":       "Only letters and numbers",
	"validation.phone":           "Invalid phone number",
	"validation.numeric":         "Only numbers",
	"validation.in":              "Invalid value",
	"validation.boolean":         "Invalid boolean value",
	"validation.between":         "Must be between %s and %s",
	"validation.confirmed":       "Must be confirmed",
	"validation.unique":          "Already taken",
	"validation.required_if":     "Required",
	"validation.accepted_if":     "Must be accepted",
	"validation.declined_if":     "Must be declined",
	"validation.required_unless": "Required",
	"validation.accepted_unless": "Must be accepted",
	"validation.declined_unless": "Must be declined",
	"validation.required_with":   "Required",
	"validation.accepted_with":   "Must be accepted",

	/* Errors (used for notifications, pages, etc.) */
	"errors.not_found":           "Page not found",
	"errors.page.not_found_desc": "The page you're looking for doesn't exist or may have been moved.",

	"errors.internal":           "Something went wrong",
	"errors.page.internal_desc": "An unexpected error occurred on our end. Please try again later.",

	"errors.forbidden":           "Access denied",
	"errors.page.forbidden_desc": "You don't have permission to view this page.",

	"errors.unauthorized":           "Unauthorized",
	"errors.page.unauthorized_desc": "You need to log in to access this page.",

	"errors.bad_request":           "Bad request",
	"errors.page.bad_request_desc": "Your request was invalid or malformed.",

	"errors.service_unavailable":           "Service unavailable",
	"errors.page.service_unavailable_desc": "The service is temporarily unavailable. Please try again later.",

	"errors.default":           "Error",
	"errors.page.default_desc": "Something went wrong (error %d).",
}
