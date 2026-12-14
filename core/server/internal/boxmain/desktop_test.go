package boxmain

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDesktopProfiles(t *testing.T) {
	raw, err := os.ReadFile("testdata/desktop.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, profile := range map[string]string{
		"xhttp":      "",
		"hy2":        `{"type":"hysteria2","tls":{"enabled":true,"server_name":"example.org","insecure":false,"disable_sni":false,"certificate":""},"password":"example","up_mbps":0,"down_mbps":0}`,
		"ss":         `{"type":"shadowsocks","method":"aes-256-gcm","password":"example","udp_over_tcp":false}`,
		"vless-grpc": `{"type":"vless","flow":"","uuid":"11111111-1111-4111-8111-111111111111","transport":{"type":"grpc","service_name":"test"},"tls":{"enabled":true,"server_name":"example.org"},"packet_encoding":"xudp"}`,
		"vless-tcp":  `{"type":"vless","flow":"xtls-rprx-vision","uuid":"11111111-1111-4111-8111-111111111111","tls":{"enabled":true,"utls":{"enabled":true,"fingerprint":"chrome"},"server_name":"example.org","reality":{"enabled":true,"public_key":"AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8","short_id":"aaaa"}},"packet_encoding":"xudp"}`,
	} {
		t.Run(name, func(t *testing.T) {
			var config map[string]any
			if err := json.Unmarshal(raw, &config); err != nil {
				t.Fatal(err)
			}
			config["inbounds"].([]any)[0].(map[string]any)["listen_port"] = 0
			if profile != "" {
				out := map[string]any{"tag": "proxy", "server": "example.invalid", "server_port": 443}
				if err := json.Unmarshal([]byte(profile), &out); err != nil {
					t.Fatal(err)
				}
				config["outbounds"].([]any)[0] = out
			}
			data, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			if err := Check(data); err != nil {
				t.Fatal(err)
			}
			b, cancel, err := Create(data)
			if err != nil {
				t.Fatal(err)
			}
			defer cancel()
			defer b.Close()
			if b.Outbound().Default().Tag() != "proxy" {
				t.Fatal("unexpected default route")
			}
		})
	}
}
