package core

import (
	"sync"
)

var Registry = &BaseRegistry{
	panels: make([]Panel, 0),
}

type BaseRegistry struct {
	panels []Panel
	mu     sync.RWMutex // Add mutex for thread safety
}

func GetRegistry() *BaseRegistry {
	return Registry
}

// Thread-safe methods
func (r *BaseRegistry) GetPanels() []Panel {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent external modification
	panels := make([]Panel, len(r.panels))
	copy(panels, r.panels)
	return panels
}

func (r *BaseRegistry) RegisterPanel(panel Panel) *BaseRegistry {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.panels = append(r.panels, panel)
	return r
}

func (r *BaseRegistry) GetPanelSlugs() []string {
	slugs := make([]string, 0)
	for _, panel := range r.panels {
		slugs = append(slugs, panel.GetSlug())
	}
	return slugs
}

func (r *BaseRegistry) GetPanelBySlug(find string) (*Panel, bool) {
	for _, panel := range r.panels {
		if find == panel.GetSlug() {
			return &panel, true
		}
	}
	return nil, false
}
