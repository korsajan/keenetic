package keenetic

import (
	"context"
	"iter"
	"maps"
)

type InterfaceMap map[string]Interface

type Interface struct {
	ID               string     `json:"id"`
	Index            int        `json:"index"`
	InterfaceName    string     `json:"interface-name"`
	Label            string     `json:"label,omitempty"`
	Type             string     `json:"type"`
	Description      string     `json:"description,omitempty"`
	Traits           []string   `json:"traits"`
	Link             string     `json:"link"`
	Connected        string     `json:"connected,omitempty"`
	State            string     `json:"state,omitempty"`
	MTU              int        `json:"mtu,omitempty"`
	TxQueueLength    int        `json:"tx-queue-length,omitempty"`
	AdminOnly        bool       `json:"admin-only"`
	Address          string     `json:"address,omitempty"`
	Mask             string     `json:"mask,omitempty"`
	Uptime           int        `json:"uptime,omitempty"`
	Global           bool       `json:"global,omitempty"`
	DefaultGW        bool       `json:"defaultgw,omitempty"`
	Priority         int        `json:"priority,omitempty"`
	SecurityLevel    string     `json:"security-level,omitempty"`
	Group            string     `json:"group,omitempty"`
	UsedBy           []string   `json:"usedby,omitempty"`
	IPv6             IPv6Info   `json:"ipv6,omitempty"`
	MAC              string     `json:"mac,omitempty"`
	AuthType         string     `json:"auth-type,omitempty"`
	Speed            string     `json:"speed,omitempty"`
	Duplex           string     `json:"duplex,omitempty"`
	AutoNegotiation  string     `json:"auto-negotiation,omitempty"`
	FlowControl      string     `json:"flow-control,omitempty"`
	EEE              string     `json:"eee,omitempty"`
	CableDiagnostics bool       `json:"cable-diagnostics,omitempty"`
	Port             *Interface `json:"port,omitempty"`
	HwState          string     `json:"hwstate,omitempty"`
	Bitrate          int        `json:"bitrate,omitempty"`
	Channel          int        `json:"channel,omitempty"`
	Bandwidth        string     `json:"bandwidth,omitempty"`
	BusyChannels     []int      `json:"busy-channels,omitempty"`
	Temperature      int        `json:"temperature,omitempty"`
	SSID             string     `json:"ssid,omitempty"`
	Encryption       string     `json:"encryption,omitempty"`
	AP               string     `json:"ap,omitempty"`
	Role             []string   `json:"role,omitempty"`
	Country          string     `json:"country,omitempty"`
	Organization     string     `json:"organization,omitempty"`
	CommonName       string     `json:"common-name,omitempty"`
	TunnelProtocol   string     `json:"tunnel-protocol,omitempty"`
	Via              string     `json:"via,omitempty"`
	LocalEndpoint    string     `json:"local-endpoint-address,omitempty"`
	RemoteEndpoint   string     `json:"remote-endpoint-address,omitempty"`
	Fail             string     `json:"fail,omitempty"`
	LastChange       string     `json:"last-change,omitempty"`
	Bridge           BridgeInfo `json:"bridge,omitempty"`

	Wireguard *WireguardStatus `json:"wireguard,omitempty"`
	Details   LayerDetails     `json:"details,omitempty"`

	Summary Summary `json:"summary"`
}

type IPv6Info struct {
	Addresses []IPv6Address `json:"addresses,omitempty"`
	DefaultGW bool          `json:"defaultgw,omitempty"`
}

type IPv6Address struct {
	Address       string `json:"address"`
	PrefixLength  int    `json:"prefix-length"`
	Proto         string `json:"proto"`
	ValidLifetime string `json:"valid-lifetime"`
}

type BridgeInfo struct {
	Interfaces []BridgeInterface `json:"interface"`
}

type BridgeInterface struct {
	Link      bool   `json:"link"`
	Inherited string `json:"inherited,omitempty"`
	Interface string `json:"interface"`
}

type Summary struct {
	Layer LayerStatus `json:"layer"`
}

type LayerDetails map[string]LayerDetail

type LayerDetail struct {
	Layer  string `json:"layer"`
	Status string `json:"status"` // "running" | "pending" | "connecting" | "disabled"
	Age    int    `json:"age"`
}

type LayerStatus struct {
	Conf string `json:"conf"`
	Link string `json:"link"`
	IPv4 string `json:"ipv4,omitempty"`
	IPv6 string `json:"ipv6,omitempty"`
	Ctrl string `json:"ctrl,omitempty"`
}

type WireguardStatus struct {
	PublicKey  string          `json:"public-key"`
	ListenPort int             `json:"listen-port"`
	Status     string          `json:"status"`
	Peers      []WireguardPeer `json:"peer"`
}

type WireguardPeer struct {
	PublicKey      string `json:"public-key"`
	Description    string `json:"description"`
	LocalPort      int    `json:"local-port"`
	RemotePort     int    `json:"remote-port"`
	Via            string `json:"via"`
	LocalEndpoint  string `json:"local-endpoint-address"`
	RemoteEndpoint string `json:"remote-endpoint-address"`
	RxBytes        int64  `json:"rxbytes"`
	TxBytes        int64  `json:"txbytes"`
	LastHandshake  int    `json:"last-handshake"`
	Online         bool   `json:"online"`
	Enabled        bool   `json:"enabled"`
	FwMark         int64  `json:"fwmark"`
}

func (c *Client) GetInterfaces(ctx context.Context) (iter.Seq[Interface], error) {
	var interfaces InterfaceMap
	err := c.Get(ctx, "/rci/show/interface", &interfaces)
	return maps.Values(interfaces), err
}

func (c *Client) GetInterface(ctx context.Context, name string) (*Interface, error) {
	var iface Interface
	err := c.Get(ctx, "/rci/show/interface?name="+name, &iface)
	return &iface, err
}
