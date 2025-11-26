package templates

var RuleAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/rules",
}

var RuleAliasTemplate = `
/////////////
/// Rules ///
/////////////
// General
func RuleRequired() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Required[*{{.QualifiedTypeName}}]()
}
func RuleRequiredIf(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredIf[*{{.QualifiedTypeName}}](field, equals)
}
func RuleRequiredUnless(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredUnless[*{{.QualifiedTypeName}}](field, equals)
}
func RuleRequiredWith(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredWith[*{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithAll(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredWithAll[*{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithout(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredWithout[*{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithoutAll(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.RequiredWithoutAll[*{{.QualifiedTypeName}}](fields)
}
func RuleSometimes(inner rules.ValidationCallback[*{{.QualifiedTypeName}}]) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Sometimes[*{{.QualifiedTypeName}}](inner)
}
func RuleAnyOf(r ...rules.ValidationCallback[*{{.QualifiedTypeName}}]) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.AnyOf[*{{.QualifiedTypeName}}](r...)
}
func RuleBail(r ...rules.ValidationCallback[*{{.QualifiedTypeName}}]) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Bail[*{{.QualifiedTypeName}}](r...)
}
func RuleFilled() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Filled[*{{.QualifiedTypeName}}]()
}
func RuleMissing() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Missing[*{{.QualifiedTypeName}}]()
}
func RuleMissingIf(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MissingIf[*{{.QualifiedTypeName}}](field, equals)
}
func RuleMissingUnless(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MissingUnless[*{{.QualifiedTypeName}}](field, equals)
}
func RuleMissingWith(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MissingWith[*{{.QualifiedTypeName}}](fields)
}
func RuleMissingWithAll(fields []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MissingWithAll[*{{.QualifiedTypeName}}](fields)
}
func RuleProhibited() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Prohibited[*{{.QualifiedTypeName}}]()
}
func RuleProhibitedIf(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ProhibitedIf[*{{.QualifiedTypeName}}](field, equals)
}
func RuleProhibitedUnless(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ProhibitedUnless[*{{.QualifiedTypeName}}](field, equals)
}
func RuleProhibits(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Prohibits[*{{.QualifiedTypeName}}](other)
}

// Arrays
func RuleArrayBetween(min, max int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayBetween[*{{.QualifiedTypeName}}](min, max)
}
func RuleArrayContains(needle string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayContains[*{{.QualifiedTypeName}}](needle)
}
func RuleArrayDoesntContain(needle string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayDoesntContain[*{{.QualifiedTypeName}}](needle)
}
func RuleDistinct() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Distinct[*{{.QualifiedTypeName}}]()
}
func RuleInArray(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.InArray[*{{.QualifiedTypeName}}](other)
}
func RuleMinCount(min int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MinCount[*{{.QualifiedTypeName}}](min)
}
func RuleMaxCount(max int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MaxCount[*{{.QualifiedTypeName}}](max)
}
func RuleCountBetween(min, max int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.CountBetween[*{{.QualifiedTypeName}}](min, max)
}
func RuleArrayMax(max int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayMax[*{{.QualifiedTypeName}}](max)
}
func RuleArrayMin(min int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayMin[*{{.QualifiedTypeName}}](min)
}
func RuleArraySize(exact int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArraySize[*{{.QualifiedTypeName}}](exact)
}
func RuleArrayDistinct() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ArrayDistinct[*{{.QualifiedTypeName}}]()
}

// Booleans
func RuleAccepted() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Accepted[*{{.QualifiedTypeName}}]()
}
func RuleAcceptedIf(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.AcceptedIf[*{{.QualifiedTypeName}}](field, equals)
}
func RuleBoolean() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Boolean[*{{.QualifiedTypeName}}]()
}
func RuleDeclined() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Declined[*{{.QualifiedTypeName}}]()
}
func RuleDeclinedIf(field, equals string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DeclinedIf[*{{.QualifiedTypeName}}](field, equals)
}

// Dates
func RuleDateFormat(layout string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DateFormat[*{{.QualifiedTypeName}}](layout)
}
func RuleAfter(layout, min string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.After[*{{.QualifiedTypeName}}](layout, min)
}
func RuleAfterOrEqual(layout, min string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.AfterOrEqual[*{{.QualifiedTypeName}}](layout, min)
}
func RuleBefore(layout, max string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Before[*{{.QualifiedTypeName}}](layout, max)
}
func RuleBeforeOrEqual(layout, max string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.BeforeOrEqual[*{{.QualifiedTypeName}}](layout, max)
}
func RuleDateEquals(layout, exact string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DateEquals[*{{.QualifiedTypeName}}](layout, exact)
}
func RuleDifferentDateField(other, layout string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DifferentDateField[*{{.QualifiedTypeName}}](other, layout)
}
func RuleTimezone() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Timezone[*{{.QualifiedTypeName}}]()
}

// Numbers
func RuleNumeric() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Numeric[*{{.QualifiedTypeName}}]()
}
func RuleDecimal(maxDecimalPlaces int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Decimal[*{{.QualifiedTypeName}}](maxDecimalPlaces)
}
func RuleInteger() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.IntegerRule[*{{.QualifiedTypeName}}]()
}
func RuleBetweenNumber(min, max float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.BetweenNumber[*{{.QualifiedTypeName}}](min, max)
}
func RuleDifferentNumberField(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DifferentNumberField[*{{.QualifiedTypeName}}](other)
}
func RuleDigits(n int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Digits[*{{.QualifiedTypeName}}](n)
}
func RuleDigitsBetween(min, max int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DigitsBetween[*{{.QualifiedTypeName}}](min, max)
}
func RuleGreaterThan(threshold float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.GreaterThan[*{{.QualifiedTypeName}}](threshold)
}
func RuleGreaterThanOrEqual(threshold float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.GreaterThanOrEqual[*{{.QualifiedTypeName}}](threshold)
}
func RuleLessThan(threshold float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.LessThan[*{{.QualifiedTypeName}}](threshold)
}
func RuleLessThanOrEqual(threshold float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.LessThanOrEqual[*{{.QualifiedTypeName}}](threshold)
}
func RuleMaxNumber(max float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MaxNumber[*{{.QualifiedTypeName}}](max)
}
func RuleMaxDigits(n int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MaxDigits[*{{.QualifiedTypeName}}](n)
}
func RuleMinNumber(min float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MinNumber[*{{.QualifiedTypeName}}](min)
}
func RuleMinDigits(n int) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MinDigits[*{{.QualifiedTypeName}}](n)
}
func RuleMultipleOf(k float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MultipleOf[*{{.QualifiedTypeName}}](k)
}
func RuleSizeNumber(exact float64) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.SizeNumber[*{{.QualifiedTypeName}}](exact)
}

// Strings
func RuleAlpha() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Alpha[*{{.QualifiedTypeName}}]()
}
func RuleAlphaNumeric() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.AlphaNumeric[*{{.QualifiedTypeName}}]()
}
func RuleEmail() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Email[*{{.QualifiedTypeName}}]()
}
func RuleIn(allowed []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.In[*{{.QualifiedTypeName}}](allowed)
}
func RuleNotIn(forbidden []string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.NotIn[*{{.QualifiedTypeName}}](forbidden)
}
func RuleMatches(pattern, msg string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Matches[*{{.QualifiedTypeName}}](pattern, msg)
}
func RuleURL() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.URL[*{{.QualifiedTypeName}}]()
}
func RuleUUID() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.UUID[*{{.QualifiedTypeName}}]()
}
func RuleActiveURL() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ActiveURL[*{{.QualifiedTypeName}}]()
}
func RuleAlphaDash() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.AlphaDash[*{{.QualifiedTypeName}}]()
}
func RuleAscii() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Ascii[*{{.QualifiedTypeName}}]()
}
func RuleConfirmed(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Confirmed[*{{.QualifiedTypeName}}](other)
}
func RuleDifferentField(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DifferentField[*{{.QualifiedTypeName}}](other)
}
func RuleDoesntStartWith(prefixes ...string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DoesntStartWith[*{{.QualifiedTypeName}}](prefixes...)
}
func RuleDoesntEndWith(suffixes ...string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.DoesntEndWith[*{{.QualifiedTypeName}}](suffixes...)
}
func RuleEndsWith(suffixes ...string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.EndsWith[*{{.QualifiedTypeName}}](suffixes...)
}
func RuleHexColor() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.HexColor[*{{.QualifiedTypeName}}]()
}
func RuleIPAddress() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.IPAddress[*{{.QualifiedTypeName}}]()
}
func RuleJson() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Json[*{{.QualifiedTypeName}}]()
}
func RuleLowercase() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Lowercase[*{{.QualifiedTypeName}}]()
}
func RuleMACAddress() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.MACAddress[*{{.QualifiedTypeName}}]()
}
func RuleNotRegex(pattern, msg string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.NotRegexRule[*{{.QualifiedTypeName}}](pattern, msg)
}
func RuleSameField(other string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.SameField[*{{.QualifiedTypeName}}](other)
}
func RuleStartsWith(prefixes ...string) rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.StartsWithRule[*{{.QualifiedTypeName}}](prefixes...)
}
func RuleUppercase() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.Uppercase[*{{.QualifiedTypeName}}]()
}
func RuleULID() rules.ValidationCallback[*{{.QualifiedTypeName}}] {
	return rules.ULID[*{{.QualifiedTypeName}}]()
}
`
