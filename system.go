package keenetic

import (
	"context"
)

type SystemInfo struct {
	Hostname   string `json:"hostname"`
	Domainname string `json:"domainname"`
	Cpuload    int    `json:"cpuload"`
	Memory     string `json:"memory"`
	Swap       string `json:"swap"`
	MemTotal   int    `json:"memtotal"`
	MemFree    int    `json:"memfree"`
	MemBuffers int    `json:"membuffers"`
	Memcache   int    `json:"memcache"`
	SwapTotal  int    `json:"swaptotal"`
	SwapFree   int    `json:"swapfree"`
	Uptime     string `json:"uptime"`
	ConnTotal  int    `json:"conntotal"`
	ConnFree   int    `json:"connfree"`
}

func (c *Client) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	var info SystemInfo
	if err := c.Get(ctx, "/rci/show/system", &info); err != nil {
		return nil, err
	}
	return &info, nil
}
