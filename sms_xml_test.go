package simpay

import (
	"encoding/xml"
	"testing"
)

// Fields as ipn posts them; sign is sha256(sms_id.sms_text.sms_from.send_number.send_time.key), computed in PHP.
func smsXmlRequest(sign string) map[string]interface{} {
	return map[string]interface{}{
		"sms_id":      "1",
		"sms_text":    "TEXT",
		"sms_from":    "48500",
		"send_number": "7055",
		"send_time":   "1770000000",
		"sign":        sign,
	}
}

func TestSmsXmlAcceptsRequestSignedLikeIpn(t *testing.T) {
	s := NewSmsXml("hashing-key")
	if !s.CheckParameters(smsXmlRequest("db5c92e1cbefa35d9e2f6f3acc0dea02ae999fe81ac794f0a059b66f74c3a443")) {
		t.Fatal("valid request rejected")
	}
}

func TestSmsXmlRejectsTamperedRequest(t *testing.T) {
	s := NewSmsXml("hashing-key")
	m := smsXmlRequest("db5c92e1cbefa35d9e2f6f3acc0dea02ae999fe81ac794f0a059b66f74c3a443")
	m["send_number"] = "92555"
	if s.CheckParameters(m) {
		t.Fatal("tampered request accepted")
	}
}

func TestSmsXmlResponseHasTextInsideSmsText(t *testing.T) {
	// ipn reads the reply with simplexml as $xml['sms-text'].
	var r struct {
		XMLName xml.Name `xml:"sms-response"`
		Text    string   `xml:"sms-text"`
	}
	if err := xml.Unmarshal([]byte(NewSmsXml("k").GenerateXml("Twoj kod: ABC123")), &r); err != nil {
		t.Fatal(err)
	}
	if r.Text != "Twoj kod: ABC123" {
		t.Fatalf("sms-text = %q", r.Text)
	}
}
