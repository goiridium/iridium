package translations

var Fr = map[string]string{
	/* Validation */
	"validation.accepted":        "Doit être accepté",
	"validation.required":        "Obligatoire",
	"validation.email":           "Adresse e-mail invalide",
	"validation.url":             "URL invalide",
	"validation.min":             "Trop court",
	"validation.max":             "Trop long",
	"validation.alpha":           "Seulement des lettres",
	"validation.alpha_dash":      "Seulement des lettres, tirets et underscores",
	"validation.alpha_num":       "Seulement des lettres et des chiffres",
	"validation.phone":           "Numéro de téléphone invalide",
	"validation.numeric":         "Seulement des chiffres",
	"validation.in":              "Valeur invalide",
	"validation.boolean":         "Valeur booléenne invalide",
	"validation.between":         "Doit être entre %s et %s",
	"validation.confirmed":       "Doit être confirmé",
	"validation.unique":          "Déjà pris",
	"validation.required_if":     "Obligatoire",
	"validation.accepted_if":     "Doit être accepté",
	"validation.declined_if":     "Doit être refusé",
	"validation.required_unless": "Obligatoire",
	"validation.accepted_unless": "Doit être accepté",
	"validation.declined_unless": "Doit être refusé",
	"validation.required_with":   "Obligatoire",
	"validation.accepted_with":   "Doit être accepté",

	/* Errors (used for notifications, pages, etc.) */
	"errors.not_found":           "Page introuvable",
	"errors.page.not_found_desc": "La page que vous cherchez n'existe pas ou a peut-être été déplacée.",

	"errors.internal":           "Une erreur est survenue",
	"errors.page.internal_desc": "Une erreur inattendue s'est produite de notre côté. Veuillez réessayer plus tard.",

	"errors.forbidden":           "Accès refusé",
	"errors.page.forbidden_desc": "Vous n'avez pas la permission d'accéder à cette page.",

	"errors.unauthorized":           "Non autorisé",
	"errors.page.unauthorized_desc": "Vous devez être connecté pour accéder à cette page.",

	"errors.bad_request":           "Requête invalide",
	"errors.page.bad_request_desc": "Votre requête est invalide ou mal formée.",

	"errors.service_unavailable":           "Service indisponible",
	"errors.page.service_unavailable_desc": "Le service est temporairement indisponible. Veuillez réessayer plus tard.",

	"errors.default":           "Erreur",
	"errors.page.default_desc": "Une erreur est survenue (erreur %d).",
}
