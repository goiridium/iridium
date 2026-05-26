package navigation

import (
	"reflect"
	"testing"
)

// helper: build a NavBar with pre-grouped links (Link left nil; GroupedLinks
// only reads the Group field).
func navBarWith(groupOrder map[string]int, groups ...string) *NavBar {
	links := make([]*NavLinkGroup, 0, len(groups))
	for _, g := range groups {
		links = append(links, &NavLinkGroup{Group: g})
	}
	return &NavBar{Links: links, GroupOrder: groupOrder}
}

func TestGroupedLinksOrdering(t *testing.T) {
	t.Run("no GroupOrder preserves insertion order", func(t *testing.T) {
		nb := navBarWith(nil, "Content", "Admin", "Reports")
		got := nb.GroupedLinks().Keys()
		want := []string{"Content", "Admin", "Reports"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want %v, got %v", want, got)
		}
	})

	t.Run("explicit order sorts groups; unlisted default to 0", func(t *testing.T) {
		// Admin lifted above defaults (-1), Reports pushed below (1); Content
		// is unlisted (0) so it stays between them in insertion order.
		nb := navBarWith(map[string]int{"Admin": -1, "Reports": 1}, "Content", "Admin", "Reports")
		got := nb.GroupedLinks().Keys()
		want := []string{"Admin", "Content", "Reports"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want %v, got %v", want, got)
		}
	})

	t.Run("ties keep insertion order (stable)", func(t *testing.T) {
		// All same explicit order -> insertion order preserved.
		nb := navBarWith(map[string]int{"A": 5, "B": 5, "C": 5}, "C", "A", "B")
		got := nb.GroupedLinks().Keys()
		want := []string{"C", "A", "B"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want %v, got %v", want, got)
		}
	})

	t.Run("links sharing a group collapse into one ordered entry", func(t *testing.T) {
		nb := navBarWith(map[string]int{"Z": -1}, "A", "Z", "A", "Z")
		got := nb.GroupedLinks().Keys()
		want := []string{"Z", "A"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want %v, got %v", want, got)
		}
	})
}
