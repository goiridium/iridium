package words

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	for name, want := range map[string][]string{
		"":              nil,
		"Name":          {"Name"},
		"FirstName":     {"First", "Name"},
		"userID":        {"user", "ID"},
		"first_name":    {"first", "name"},
		"_Hidden__Name": {"Hidden", "Name"},

		// Initialisms stay whole.
		"ID":         {"ID"},
		"CategoryID": {"Category", "ID"},
		"APIKey":     {"API", "Key"},
		"HTMLBody":   {"HTML", "Body"},
		"DNSServer":  {"DNS", "Server"},
		"XAxis":      {"X", "Axis"},
		"SMSOptIn":   {"SMS", "Opt", "In"},
		"IDs":        {"IDs"},
		"UserIDs":    {"User", "IDs"},
		"URLsSeen":   {"URLs", "Seen"},

		// Digits.
		"Address2":      {"Address", "2"},
		"Level3Support": {"Level", "3", "Support"},
		"MD5Hash":       {"MD5", "Hash"},
		"S3Key":         {"S3", "Key"},
		"B2BCustomer":   {"B2B", "Customer"},
		"Model3DView":   {"Model", "3D", "View"},
		"K8sCluster":    {"K8s", "Cluster"},

		// Initialisms and names in mixed case.
		"OAuthToken":     {"OAuth", "Token"},
		"OAuth2Token":    {"OAuth", "2", "Token"},
		"IPv4Address":    {"IPv4", "Address"},
		"GitHubURL":      {"GitHub", "URL"},
		"IsLinkedInUser": {"Is", "LinkedIn", "User"},
		"LinkedInvoice":  {"Linked", "Invoice"},

		// Other alphabets.
		"ÉtatCivil": {"État", "Civil"},
		"ИмяФайла":  {"Имя", "Файла"},
		"名前":        {"名前"},
	} {
		if got := Split(name); !slices.Equal(got, want) {
			t.Errorf("Split(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSentenceAndTitle(t *testing.T) {
	for _, test := range []struct{ name, sentence, title string }{
		{"", "", ""},
		{"Name", "Name", "Name"},
		{"status", "Status", "Status"},
		{"FirstName", "First name", "First Name"},
		{"BlogPost", "Blog post", "Blog Post"},
		{"blog_posts", "Blog posts", "Blog Posts"},
		{"PublishedAt", "Published at", "Published At"},
		{"CategoryID", "Category ID", "Category ID"},
		{"HTMLBody", "HTML body", "HTML Body"},
		{"RelatedIDs", "Related IDs", "Related IDs"},
		{"PlanB", "Plan B", "Plan B"},
		{"Address2", "Address 2", "Address 2"},
		{"LastOAuthLogin", "Last OAuth login", "Last OAuth Login"},
		{"LinkedIn", "LinkedIn", "LinkedIn"},
		{"HasWhatsApp", "Has WhatsApp", "Has WhatsApp"},
		{"OtherK8sCluster", "Other K8s cluster", "Other K8s Cluster"},
		{"étatCivil", "État civil", "État Civil"},
	} {
		if got := Sentence(test.name); got != test.sentence {
			t.Errorf("Sentence(%q) = %q, want %q", test.name, got, test.sentence)
		}
		if got := Title(test.name); got != test.title {
			t.Errorf("Title(%q) = %q, want %q", test.name, got, test.title)
		}
	}
}

func TestLabel(t *testing.T) {
	for path, want := range map[string]string{
		"PublishedAt":         "Published at",
		"Address.City":        "City",
		"Lines[2].UnitPrice":  "Unit price",
		"PhoneNumbers[0]":     "Phone numbers",
		"Order.Customer.VATs": "VATs",
		"type":                "Type",

		// Wording an app gave a column or field of its own stays.
		"":              "",
		"Full name":     "Full name",
		"Created By":    "Created By",
		"Paid?":         "Paid?",
		"No. of guests": "No. of guests",
		"Total (CAD)":   "Total (CAD)",
		"in-stock":      "in-stock",
		"v1.2":          "v1.2",
		"_":             "_",
	} {
		if got := Label(path); got != want {
			t.Errorf("Label(%q) = %q, want %q", path, got, want)
		}
	}
}
