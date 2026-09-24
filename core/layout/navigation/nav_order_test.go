package navigation

import "testing"

// Entries with the same order and name used a non-stable sort, so their
// relative position depended on sort internals and could differ between
// requests. They are now ordered by key as a final tie-breaker.
func TestNavOrderingIsDeterministicForTies(t *testing.T) {
	entry := func(key string) *NavLinkGroup {
		return &NavLinkGroup{Order: 1, Link: &NavLink{Name: "Reports", Key: key}}
	}
	bar := &NavBar{Links: []*NavLinkGroup{entry("/admin/reports-b"), entry("/admin/reports-a")}}
	bar.Links[0].SubGroups = []*NavLinkGroup{entry("/admin/reports-b/z"), entry("/admin/reports-b/y")}

	bar.Sort()

	if bar.Links[0].Link.Key != "/admin/reports-a" || bar.Links[1].Link.Key != "/admin/reports-b" {
		t.Fatalf("top-level order = %s, %s", bar.Links[0].Link.Key, bar.Links[1].Link.Key)
	}
	sub := bar.Links[1].SubGroups
	if sub[0].Link.Key != "/admin/reports-b/y" || sub[1].Link.Key != "/admin/reports-b/z" {
		t.Fatalf("nested order = %s, %s", sub[0].Link.Key, sub[1].Link.Key)
	}
}
