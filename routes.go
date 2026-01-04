package keenetic

import (
	"context"
	"iter"
	"slices"
)

type (
	RoutesInfo []RouteInfo
	RouteInfo  struct {
		Destination string `json:"destination"`
		Gateway     string `json:"gateway"`
		Interface   string `json:"interface"`
		Metric      int    `json:"metric"`
		Flags       string `json:"flags"`
		Rejecting   bool   `json:"rejecting"`
		Proto       string `json:"proto"`
		Floating    bool   `json:"floating"`
		Static      bool   `json:"static"`
	}
	Route struct {
		Host      string `json:"host"`
		Mask      string `json:"mask,omitzero"`
		Network   string `json:"network,omitzero"`
		Gateway   string `json:"gateway"`
		Interface string `json:"interface"`
		Comment   string `json:"comment"`
		Reject    bool   `json:"reject"`
		Auto      bool   `json:"auto"`
		No        bool   `json:"no,omitempty"`
	}
)

func (c *Client) RoutesInfo(ctx context.Context) (iter.Seq[RouteInfo], error) {
	var routesInfo = make(RoutesInfo, 0)
	err := c.Get(ctx, "/rci/show/ip/route", &routesInfo)
	return slices.Values(routesInfo), err
}

func (c *Client) AddRoute(ctx context.Context, route Route, autoSave bool) error {
	if !autoSave {
		return c.Post(ctx, "/rci/ip/route", route)
	}
	return c.executeBatch(ctx,
		IPRouteCommand{route: route},
		SystemSaveCommand{},
	)
}

func (c *Client) DeleteRoute(ctx context.Context, host, iface string, autoSave bool) error {
	route := Route{
		Host:      host,
		Interface: iface,
		No:        true,
	}

	if !autoSave {
		return c.Post(ctx, "/rci/ip/route", route)
	}

	return c.executeBatch(ctx,
		IPRouteCommand{route: route},
		SystemSaveCommand{},
	)
}
