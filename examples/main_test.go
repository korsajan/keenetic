package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/korsajan/keenetic"
)

func TestBasicExample(t *testing.T) {
	server := newMockServer()
	defer server.Close()

	client := keenetic.NewClient(server.URL, keenetic.Auth{
		Login:    "admin",
		Password: "password",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	info, err := client.GetSystemInfo(ctx)
	if err != nil {
		t.Fatalf("get system info: %v", err)
	}

	if info.Hostname != "Keenetic-Test" {
		t.Errorf("expected hostname 'Keenetic-Test', got '%s'", info.Hostname)
	}

	devices, err := client.GetDevicesInfo(ctx)
	if err != nil {
		t.Fatalf("get devices: %v", err)
	}

	count := 0
	for range devices {
		count++
	}

	if count != 2 {
		t.Errorf("expected 2 devices, got %d", count)
	}
}

func newMockServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("X-NDM-Realm", "KeeneticOS")
			w.Header().Set("X-NDM-Challenge", "12345678")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/rci/show/system", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"hostname": "Keenetic-Test",
			"uptime":   "5 days, 12:34:56",
			"cpuload":  25,
			"memtotal": 262144,
			"memfree":  131072,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("/rci/show/ip/hotspot", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"host": []map[string]any{
				{
					"mac":    "aa:bb:cc:dd:ee:01",
					"ip":     "192.168.1.100",
					"name":   "iPhone",
					"active": true,
					"link":   "up",
					"rssi":   -45,
					"ssid":   "WiFi-5G",
					"txrate": 866,
				},
				{
					"mac":    "aa:bb:cc:dd:ee:02",
					"ip":     "192.168.1.101",
					"name":   "Laptop",
					"active": true,
					"link":   "up",
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	return httptest.NewServer(mux)
}
