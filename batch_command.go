package keenetic

type IPRouteCommand struct {
	route Route
}

func (c IPRouteCommand) Map() map[string]any {
	return map[string]any{
		"ip": map[string]any{
			"route": c.route,
		},
	}
}

type IPHotspotCommand struct {
	Mac      string `json:"mac"`
	Access   string `json:"access,omitempty"`
	Priority int    `json:"priority,omitempty"`
}

func (c IPHotspotCommand) Map() map[string]any {
	return map[string]any{
		"ip": map[string]any{
			"hotspot": map[string]any{
				"host": c,
			},
		},
	}
}

type SystemSaveCommand struct{}

func (c SystemSaveCommand) Map() map[string]any {
	return map[string]any{
		"system": map[string]any{
			"configuration": map[string]any{
				"save": map[string]any{},
			},
		},
	}
}
