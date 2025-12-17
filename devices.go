package keenetic

import (
	"context"
	"iter"
)

const (
	defaultRoute = "0.0.0.0"
)

type HotspotResponse struct {
	Host []Device `json:"host"`
}

type Device struct {
	Mac       string `json:"mac"`
	Via       string `json:"via"`
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	Name      string `json:"name"`
	Interface struct {
		Id          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"interface,omitempty"`
	Registered    bool     `json:"registered"`
	Access        string   `json:"access"`
	Schedule      string   `json:"schedule"`
	Priority      int      `json:"priority"`
	Active        bool     `json:"active"`
	Rxbytes       int64    `json:"rxbytes"`
	Txbytes       int      `json:"txbytes"`
	Link          string   `json:"link,omitempty"`
	Ssid          string   `json:"ssid,omitempty"`
	Ap            string   `json:"ap,omitempty"`
	Psm           bool     `json:"psm,omitempty"`
	Mld           bool     `json:"mld,omitempty"`
	Authenticated bool     `json:"authenticated,omitempty"`
	Txrate        int      `json:"txrate,omitempty"`
	Ht            int      `json:"ht,omitempty"`
	Mode          string   `json:"mode,omitempty"`
	Gi            int      `json:"gi,omitempty"`
	Rssi          int      `json:"rssi,omitempty"`
	Mcs           int      `json:"mcs,omitempty"`
	Txss          int      `json:"txss,omitempty"`
	Ebf           bool     `json:"ebf,omitempty"`
	DlMu          bool     `json:"dl-mu,omitempty"`
	UlMu          bool     `json:"ul-mu,omitempty"`
	DlOfdma       bool     `json:"dl-ofdma,omitempty"`
	Field31       []string `json:"_11,omitempty"`
	Security      string   `json:"security,omitempty"`
	Uptime        int      `json:"uptime"`
	FirstSeen     int      `json:"first-seen,omitempty"`
	LastSeen      int      `json:"last-seen,omitempty"`
	TrafficShape  struct {
		Rx       int    `json:"rx"`
		Tx       int    `json:"tx"`
		Mode     string `json:"mode"`
		Schedule string `json:"schedule"`
	} `json:"traffic-shape"`
	Dhcp struct {
		Expires int  `json:"expires,omitempty"`
		Static  bool `json:"static,omitempty"`
	} `json:"dhcp,omitempty"`
	AutoNegotiation bool   `json:"auto-negotiation,omitempty"`
	Speed           int    `json:"speed,omitempty"`
	Duplex          bool   `json:"duplex,omitempty"`
	Port            string `json:"port,omitempty"`
	SystemMode      string `json:"system-mode,omitempty"`
	HttpPort        int    `json:"http-port,omitempty"`
	HttpHost        string `json:"http-host,omitempty"`
	Region          string `json:"region,omitempty"`
	Description     string `json:"description,omitempty"`
	Firmware        string `json:"firmware,omitempty"`
	Roam            string `json:"roam,omitempty"`
}

func (d *Device) IsOnline() bool {
	return d.Active && d.Link == "up" && d.IP != defaultRoute
}

func (c *Client) GetDevicesInfo(ctx context.Context) (iter.Seq[Device], error) {
	hotspot := HotspotResponse{}
	if err := c.Get(ctx, "/rci/show/ip/hotspot", &hotspot); err != nil {
		return nil, err
	}
	return func(yield func(Device) bool) {
		for _, device := range hotspot.Host {
			if !yield(device) {
				return
			}
		}
	}, nil
}

func (c *Client) BlockDevice(ctx context.Context, mac string) error {
	return c.Post(ctx, "/rci/ip/hotspot/host", map[string]any{
		"mac":    mac,
		"access": "deny",
	})
}

func (c *Client) UnblockDevice(ctx context.Context, mac string) error {
	return c.Post(ctx, "/rci/ip/hotspot/host", map[string]any{
		"mac":    mac,
		"access": "permit",
	})
}

func (c *Client) SetDevicePriority(ctx context.Context, mac string, priority int) error {
	return c.Post(ctx, "/rci/ip/hotspot/host", map[string]any{
		"mac":      mac,
		"priority": priority,
	})
}
