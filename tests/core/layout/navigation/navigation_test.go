package navigation

import (
	"testing"

	"github.com/iridiumgo/iridium/core/layout/navigation"
)

func TestSortingOfSidebar(t *testing.T) {
	page1 := &navElement{
		Order: 1,
		Name:  "link_1",
		SubLinks: []navigation.INavigationElement{
			&navElement{
				Name:  "link_1_2",
				Order: 2,
			},
		},
	}
	page2 := &navElement{
		Order: 2,
		Name:  "link_2",
		SubLinks: []navigation.INavigationElement{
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
	navBar := navigation.NewNavBar("prefix", []navigation.INavigationGroup{page2, page1}, nil)
	for _, linkGroup := range navBar.GroupedLinks().Items() {
		for _, link := range linkGroup.Value {
			if link.Link.Name != order[index] {
				t.Errorf("Expected %s, got %s", order[index], link.Link.Name)
			}
			index += 1
			for _, subLink := range link.SubLinks {
				if subLink.Name != order[index] {
					t.Errorf("Expected %s, got %s", order[index], subLink.Name)
				}
				index += 1
			}
		}
	}
}
