package navigation

import (
	"testing"

	"github.com/asosick/iridium/core/layout/navigation"
)

func TestSortingOfSidebar(t *testing.T) {
	page1 := &navElement{
		Order: 1,
		Name:  "link_1",
		SubLinks: []navigation.NavigationElement{
			&navElement{
				Name:  "link_1_2",
				Order: 2,
			},
		},
	}
	page2 := &navElement{
		Order: 2,
		Name:  "link_2",
		SubLinks: []navigation.NavigationElement{
			&navElement{
				Order: 2,
				Name:  "link_2_2",
			},
			&navElement{
				Order: 1,
				Name:  "link_2_1",
			},
			&navElement{
				Order: 3,
				Name:  "link_2_3",
			},
		},
	}

	order := []string{
		"link_1",
		"link_1_2",
		"link_2",
		"link_2_1",
		"link_2_2",
		"link_2_3",
	}

	index := 0
	navBar := navigation.NewNavBar("prefix", []navigation.NavigationElement{page2, page1})
	for _, linkGroup := range navBar.GroupedLinks().Items() {
		for _, link := range linkGroup.Value {
			if link.Link.Label != order[index] {
				t.Errorf("Expected %s, got %s", order[index], link.Link.Label)
			}
			index += 1
			for _, subLink := range link.SubLinks {
				if subLink.Label != order[index] {
					t.Errorf("Expected %s, got %s", order[index], subLink.Label)
				}
				index += 1
			}
		}
	}
}
