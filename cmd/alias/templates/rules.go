package templates

var RuleAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/rules",
}

var RuleAliasTemplate = `
/////////////
/// Rules ///
/////////////
// General
func RuleRequired() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Required[{{.QualifiedTypeName}}]()
}
func RuleRequiredIf(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredIf[{{.QualifiedTypeName}}](field, equals)
}
func RuleRequiredUnless(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredUnless[{{.QualifiedTypeName}}](field, equals)
}
func RuleRequiredWith(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredWith[{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithAll(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredWithAll[{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithout(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredWithout[{{.QualifiedTypeName}}](fields)
}
func RuleRequiredWithoutAll(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.RequiredWithoutAll[{{.QualifiedTypeName}}](fields)
}
func RuleSometimes(inner rules.Rule[{{.QualifiedTypeName}}]) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Sometimes[{{.QualifiedTypeName}}](inner)
}
func RuleAnyOf(r ...rules.Rule[{{.QualifiedTypeName}}]) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.AnyOf[{{.QualifiedTypeName}}](r...)
}
func RuleBail(r ...rules.Rule[{{.QualifiedTypeName}}]) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Bail[{{.QualifiedTypeName}}](r...)
}
func RuleFilled() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Filled[{{.QualifiedTypeName}}]()
}
func RuleMissing() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Missing[{{.QualifiedTypeName}}]()
}
func RuleMissingIf(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MissingIf[{{.QualifiedTypeName}}](field, equals)
}
func RuleMissingUnless(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MissingUnless[{{.QualifiedTypeName}}](field, equals)
}
func RuleMissingWith(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MissingWith[{{.QualifiedTypeName}}](fields)
}
func RuleMissingWithAll(fields []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MissingWithAll[{{.QualifiedTypeName}}](fields)
}
func RuleProhibited() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Prohibited[{{.QualifiedTypeName}}]()
}
func RuleProhibitedIf(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ProhibitedIf[{{.QualifiedTypeName}}](field, equals)
}
func RuleProhibitedUnless(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ProhibitedUnless[{{.QualifiedTypeName}}](field, equals)
}
func RuleProhibits(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Prohibits[{{.QualifiedTypeName}}](other)
}

// Arrays
func RuleArrayBetween(min, max int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayBetween[{{.QualifiedTypeName}}](min, max)
}
func RuleArrayContains(needle string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayContains[{{.QualifiedTypeName}}](needle)
}
func RuleArrayDoesntContain(needle string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayDoesntContain[{{.QualifiedTypeName}}](needle)
}
func RuleDistinct() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Distinct[{{.QualifiedTypeName}}]()
}
func RuleInArray(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.InArray[{{.QualifiedTypeName}}](other)
}
func RuleMinCount(min int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MinCount[{{.QualifiedTypeName}}](min)
}
func RuleMaxCount(max int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MaxCount[{{.QualifiedTypeName}}](max)
}
func RuleCountBetween(min, max int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.CountBetween[{{.QualifiedTypeName}}](min, max)
}
func RuleArrayMax(max int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayMax[{{.QualifiedTypeName}}](max)
}
func RuleArrayMin(min int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayMin[{{.QualifiedTypeName}}](min)
}
func RuleArraySize(exact int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArraySize[{{.QualifiedTypeName}}](exact)
}
func RuleArrayDistinct() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ArrayDistinct[{{.QualifiedTypeName}}]()
}

// Booleans
func RuleAccepted() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Accepted[{{.QualifiedTypeName}}]()
}
func RuleAcceptedIf(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.AcceptedIf[{{.QualifiedTypeName}}](field, equals)
}
func RuleBoolean() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Boolean[{{.QualifiedTypeName}}]()
}
func RuleDeclined() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Declined[{{.QualifiedTypeName}}]()
}
func RuleDeclinedIf(field, equals string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DeclinedIf[{{.QualifiedTypeName}}](field, equals)
}

// Dates
func RuleDateFormat(layout string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DateFormat[{{.QualifiedTypeName}}](layout)
}
func RuleAfter(layout, min string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.After[{{.QualifiedTypeName}}](layout, min)
}
func RuleAfterOrEqual(layout, min string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.AfterOrEqual[{{.QualifiedTypeName}}](layout, min)
}
func RuleBefore(layout, max string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Before[{{.QualifiedTypeName}}](layout, max)
}
func RuleBeforeOrEqual(layout, max string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.BeforeOrEqual[{{.QualifiedTypeName}}](layout, max)
}
func RuleDateEquals(layout, exact string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DateEquals[{{.QualifiedTypeName}}](layout, exact)
}
func RuleDifferentDateField(other, layout string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DifferentDateField[{{.QualifiedTypeName}}](other, layout)
}
func RuleTimezone() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Timezone[{{.QualifiedTypeName}}]()
}

// Numbers
func RuleNumeric() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Numeric[{{.QualifiedTypeName}}]()
}
func RuleDecimal(maxDecimalPlaces int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Decimal[{{.QualifiedTypeName}}](maxDecimalPlaces)
}
func RuleInteger() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.IntegerRule[{{.QualifiedTypeName}}]()
}
func RuleBetweenNumber(min, max float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.BetweenNumber[{{.QualifiedTypeName}}](min, max)
}
func RuleDifferentNumberField(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DifferentNumberField[{{.QualifiedTypeName}}](other)
}
func RuleDigits(n int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Digits[{{.QualifiedTypeName}}](n)
}
func RuleDigitsBetween(min, max int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DigitsBetween[{{.QualifiedTypeName}}](min, max)
}
func RuleGreaterThan(threshold float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.GreaterThan[{{.QualifiedTypeName}}](threshold)
}
func RuleGreaterThanOrEqual(threshold float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.GreaterThanOrEqual[{{.QualifiedTypeName}}](threshold)
}
func RuleLessThan(threshold float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.LessThan[{{.QualifiedTypeName}}](threshold)
}
func RuleLessThanOrEqual(threshold float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.LessThanOrEqual[{{.QualifiedTypeName}}](threshold)
}
func RuleMaxNumber(max float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MaxNumber[{{.QualifiedTypeName}}](max)
}
func RuleMaxDigits(n int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MaxDigits[{{.QualifiedTypeName}}](n)
}
func RuleMinNumber(min float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MinNumber[{{.QualifiedTypeName}}](min)
}
func RuleMinDigits(n int) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MinDigits[{{.QualifiedTypeName}}](n)
}
func RuleMultipleOf(k float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MultipleOf[{{.QualifiedTypeName}}](k)
}
func RuleSizeNumber(exact float64) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.SizeNumber[{{.QualifiedTypeName}}](exact)
}

// Strings
func RuleAlpha() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Alpha[{{.QualifiedTypeName}}]()
}
func RuleAlphaNumeric() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.AlphaNumeric[{{.QualifiedTypeName}}]()
}
func RuleEmail() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Email[{{.QualifiedTypeName}}]()
}
func RuleIn(allowed []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.In[{{.QualifiedTypeName}}](allowed)
}
func RuleNotIn(forbidden []string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.NotIn[{{.QualifiedTypeName}}](forbidden)
}
func RuleMatches(pattern, msg string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Matches[{{.QualifiedTypeName}}](pattern, msg)
}
func RuleURL() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.URL[{{.QualifiedTypeName}}]()
}
func RuleUUID() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.UUID[{{.QualifiedTypeName}}]()
}
func RuleActiveURL() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ActiveURL[{{.QualifiedTypeName}}]()
}
func RuleAlphaDash() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.AlphaDash[{{.QualifiedTypeName}}]()
}
func RuleAscii() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Ascii[{{.QualifiedTypeName}}]()
}
func RuleConfirmed(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Confirmed[{{.QualifiedTypeName}}](other)
}
func RuleDifferentField(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DifferentField[{{.QualifiedTypeName}}](other)
}
func RuleDoesntStartWith(prefixes ...string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DoesntStartWith[{{.QualifiedTypeName}}](prefixes...)
}
func RuleDoesntEndWith(suffixes ...string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.DoesntEndWith[{{.QualifiedTypeName}}](suffixes...)
}
func RuleEndsWith(suffixes ...string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.EndsWith[{{.QualifiedTypeName}}](suffixes...)
}
func RuleHexColor() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.HexColor[{{.QualifiedTypeName}}]()
}
func RuleIPAddress() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.IPAddress[{{.QualifiedTypeName}}]()
}
func RuleJson() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Json[{{.QualifiedTypeName}}]()
}
func RuleLowercase() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Lowercase[{{.QualifiedTypeName}}]()
}
func RuleMACAddress() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.MACAddress[{{.QualifiedTypeName}}]()
}
func RuleNotRegex(pattern, msg string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.NotRegexRule[{{.QualifiedTypeName}}](pattern, msg)
}
func RuleSameField(other string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.SameField[{{.QualifiedTypeName}}](other)
}
func RuleStartsWith(prefixes ...string) rules.Rule[{{.QualifiedTypeName}}] {
	return rules.StartsWithRule[{{.QualifiedTypeName}}](prefixes...)
}
func RuleUppercase() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.Uppercase[{{.QualifiedTypeName}}]()
}
func RuleULID() rules.Rule[{{.QualifiedTypeName}}] {
	return rules.ULID[{{.QualifiedTypeName}}]()
}
`
