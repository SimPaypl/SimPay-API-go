package simpay

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"math/big"
	"strings"
)

const charset = "ABCDEFGHIJKLMNPQRSTUVWXYZ123456789"

var codes map[string]float64

func init() {
	codes = make(map[string]float64)
	codes["7055"] = 0.25
	codes["7136"] = 0.5
	codes["7255"] = 1.0
	codes["7355"] = 1.5
	codes["7455"] = 2.0
	codes["7555"] = 2.5
	codes["7636"] = 3.0
	codes["77464"] = 3.5
	codes["78464"] = 4.0
	codes["7936"] = 4.5
	codes["91055"] = 5.0
	codes["91155"] = 5.5
	codes["91455"] = 7.0
	codes["91664"] = 8.0
	codes["91955"] = 9.5
	codes["92055"] = 10.0
	codes["92555"] = 12.5
}

type SmsXml struct {
	hashingKey string
}

func NewSmsXml(hashingKey string) SmsXml {
	return SmsXml{hashingKey: hashingKey}
}

// GenerateCode returns a random 6-character code. It uses crypto/rand so codes cannot be predicted.
func (SmsXml) GenerateCode() string {
	var sb strings.Builder
	max := big.NewInt(int64(len(charset)))
	for i := 0; i < 6; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err)
		}
		sb.WriteByte(charset[n.Int64()])
	}
	return sb.String()
}

// GenerateXml returns the response SimPay expects: the text of the reply SMS inside <sms-text>.
// SimPay accepts up to 160 letters, digits, spaces and - . : , ( ) + ! /.
func (SmsXml) GenerateXml(text string) string {
	var sb strings.Builder
	_ = xml.EscapeText(&sb, []byte(text))
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?><sms-response><sms-text>" + sb.String() + "</sms-text></sms-response>"
}

func (s SmsXml) CheckParameters(m map[string]interface{}) bool {
	params := []string{"send_number", "sms_text", "sms_from", "sms_id", "send_time", "sign"}

	for _, param := range params {
		if !contains(param, m) {
			return false
		}
	}

	provided, ok := m["sign"].(string)
	expected := sign(m, s.hashingKey)
	return ok && subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func (SmsXml) GetNumberValue(number string) float64 {
	return codes[number]
}

func contains(v string, m map[string]interface{}) bool {
	for s := range m {
		if v == s {
			return true
		}
	}
	return false
}

func sign(m map[string]interface{}, hashingKey string) string {
	values := fmt.Sprintf("%v%v%v%v%v%v", m["sms_id"], m["sms_text"], m["sms_from"], m["send_number"], m["send_time"], hashingKey)
	sum := sha256.Sum256([]byte(values))
	return hex.EncodeToString(sum[:])
}
