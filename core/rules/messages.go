package rules

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/i18n"
)

// Message returns the validation message for a catalogue key, such as
// "validation.required", in the request's language: the field's own wording
// when the field being validated gives key one (a form field's
// ValidationMessages), else the catalogue's, as i18n.T(ctx, key, args...)
// gives it. args fill the message's placeholders either way.
//
// Iridium's rules build their messages with it. A custom rule that does too
// lets a field replace its message by the same key:
//
//	rules.NewValidationError(rules.Message(ctx, "validation.sku_taken", sku))
func Message(ctx any, key string, args ...any) string {
	if messages, ok := ctx.(ctxrules.IValidationMessages); ok {
		if message, ok := messages.ValidationMessage(key); ok {
			return formatMessage(message, args...)
		}
	}
	return i18n.T(ctx, append([]any{key}, args...)...)
}

// indexedPlaceholder matches the {0}, {1}, ... placeholders a message may
// use instead of fmt verbs.
var indexedPlaceholder = regexp.MustCompile(`\{\d+\}`)

// formatMessage fills a field's own message with the rule's arguments as the
// catalogue fills its messages: {0}, {1}, ... placeholders when it has them,
// else its fmt verbs (%d, %s, ...). A message with neither is used as it is,
// so a field can replace "Maximum number of characters: %d" with wording that
// leaves the number out.
func formatMessage(message string, args ...any) string {
	if len(args) == 0 {
		return message
	}
	if indexedPlaceholder.MatchString(message) {
		return indexedPlaceholder.ReplaceAllStringFunc(message, func(placeholder string) string {
			index, err := strconv.Atoi(placeholder[1 : len(placeholder)-1])
			if err != nil || index >= len(args) {
				return placeholder
			}
			return fmt.Sprint(args[index])
		})
	}
	// A message that picks its arguments by index (%[2]d) takes them all:
	// fmt reports no extra arguments once one is picked so.
	if strings.Contains(message, "%[") {
		return fmt.Sprintf(message, args...)
	}
	verbs := countVerbs(message)
	if verbs == 0 {
		return message
	}
	return fmt.Sprintf(message, args[:min(verbs, len(args))]...)
}

// countVerbs counts the fmt verbs in message, skipping escaped percent signs
// (%%), so formatMessage passes Sprintf no more arguments than the message
// takes.
func countVerbs(message string) int {
	count := 0
	for i := 0; i < len(message); i++ {
		if message[i] != '%' {
			continue
		}
		if i+1 < len(message) && message[i+1] == '%' {
			i++
			continue
		}
		if strings.TrimSpace(message[i+1:]) == "" {
			continue
		}
		count++
	}
	return count
}
