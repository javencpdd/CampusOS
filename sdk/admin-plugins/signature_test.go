package adminplugins

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestManifestAndTrust(t *testing.T) {
	raw, err := os.ReadFile("../../plugins/admin/review-hints/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	b64 := encoding.EncodeToString(pub)
	keys, err := Trust("campus=" + b64)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := Sign(raw, key)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Verify(signed, keys)
	if err != nil || len(p.Digest) != 64 || p.Manifest.ID != "review-hints" || len(p.Manifest.Rules) != 3 {
		t.Fatalf("unexpected package %v %v", p, err)
	}
	if _, err := Verify(signed, nil); err == nil {
		t.Fatal("empty trust")
	}
	for _, s := range []string{"campus=x", "A=" + b64, "a=" + b64 + ",a=" + b64, "a=" + b64 + ",b=" + b64} {
		if _, err := Trust(s); err == nil {
			t.Errorf("accepted trust %q", s)
		}
	}
	for _, tc := range [][2]string{
		{`"admin"`, `"windows"`}, {`"hostApi": 1`, `"hostApi": 2`}, {`"hostApi": 1`, `"hostApi": 1, "hostApi":1`},
		{`"target"`, `"Target"`}, {`"format": 1`, `"format": null`}, {`"1.0.0"`, `"01.0.0"`},
		{`"state": "appealed"`, `"state": "appealed","st\u0061te":"pending"`},
		{`"state": "appealed"`, `"state":""`}, {`"state": "appealed"`, ``},
		{`"hint"`, `"script":"x", "hint"`}, {`"multiple-reports"`, `"alert()"`},
		{`"five-plus"`, `"5"`}, {`"over-24h"`, `"24"`}, {`"state"`, `"body"`},
		{`"campus"`, `"other"`}, {`"moderation.queue-hints"`, `"pdf.preview"`},
		{`"rules": [`, `"rules":[` + strings.Repeat(`{"when":{"state":"pending"},"hint":"backlog"},`, MaxRules)},
	} {
		payload := bytes.Replace(raw, []byte(tc[0]), []byte(tc[1]), 1)
		sig := ed25519.Sign(key, append([]byte(purpose), payload...))
		b, _ := json.Marshal(envelope{"campus", encoding.EncodeToString(payload), encoding.EncodeToString(sig)})
		if _, err := Verify(b, keys); err == nil {
			t.Errorf("accepted %v", tc)
		}
	}
	var e envelope
	if err := json.Unmarshal(signed, &e); err != nil {
		t.Fatal(err)
	}
	old := ed25519.Sign(key, raw)
	for _, invalid := range [][]byte{
		bytes.Repeat([]byte{'x'}, MaxEnvelope+1),
		append(bytes.Clone(signed), '0'), append([]byte{0xff}, signed...),
		bytes.Replace(signed, []byte(`"keyId"`), []byte(`"keyId":"x","keyId"`), 1),
		bytes.Replace(signed, []byte(`"keyId"`), []byte(`"unknown"`), 1),
		bytes.Replace(signed, []byte(e.Payload), []byte(encoding.EncodeToString(append(bytes.Clone(raw), ' '))), 1),
		bytes.Replace(signed, []byte(e.Signature), []byte(encoding.EncodeToString(old)), 1),
		bytes.Replace(signed, []byte(e.Payload), []byte(e.Payload+`\n`), 1),
		bytes.Replace(signed, []byte(e.Payload), []byte(encoding.EncodeToString(make([]byte, MaxPayload+1))), 1),
	} {
		if _, err := Verify(invalid, keys); err == nil {
			t.Fatal("accepted invalid envelope")
		}
	}
	if Compare("1.10.0", "1.9.0") != 1 || Compare("1.1.0", "1.1.1") != -1 || Compare("1.0.0", "1.0.0") != 0 {
		t.Fatal("version order")
	}
}
