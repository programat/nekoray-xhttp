package boxmain

import (
	"strings"
	"testing"
)

const testConfig = `{
    "log":{"disabled":true},
    "outbounds":[
        {"tag":"proxy","type":"xray-xhttp","server":"example.invalid","server_port":443,
        "uuid":"11111111-1111-4111-8111-111111111111","sni":"example.org",
        "public_key":"AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8",
        "short_id":"aaaa","path":"/example","host":"example.org","mode":"auto",
        "extra":"{\"xmux\":{\"maxConcurrency\":\"8-16\"},\"xPaddingBytes\":\"100-1000\"}",
        "fingerprint":"firefox","spider_x":"/"},
        {"type":"direct","tag":"direct"}
    ],
    "route":{"final":"proxy"}
}`

func TestXHTTP(t *testing.T) {
	if err := Check([]byte(testConfig)); err != nil {
		t.Fatal(err)
	}
	instance, cancel, err := Create([]byte(testConfig))
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	defer instance.Close()
	out := instance.Outbound().Default()
	if out.Type() != "xray-xhttp" {
		t.Fatalf("unexpected outbound %s", out.Type())
	}
	if strings.Join(out.Network(), ",") != "tcp" {
		t.Fatalf("unexpected networks %v", out.Network())
	}
}

func TestXHTTPRejectInvalid(t *testing.T) {
	for _, tc := range []struct{ from, to string }{
		{"xmux", "downloadSettings"},
		{"auto", "invalid-mode"},
		{"server_port", "unknown_key"},
		{"example.org", ""},
	} {
		err := Check([]byte(strings.Replace(testConfig, tc.from, tc.to, 1)))
		if err == nil {
			t.Errorf("accepted invalid %s", tc.from)
		} else if strings.Contains(err.Error(), "11111111-1111") {
			t.Error("configuration leaked in error")
		}
	}
}
