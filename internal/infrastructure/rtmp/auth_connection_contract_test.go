package rtmp

import (
	"testing"

	"github.com/yutopp/go-amf0"
)

func TestParseGlobalCredentialsPreservesSiriusTokenContract(t *testing.T) {
	conn, _ := newGlobalConnectionForTest(t)

	tests := []struct {
		name string
		args []interface{}
	}{
		{
			name: "AMF array",
			args: []interface{}{[]interface{}{"G", "account-1", "session-token", "1700000000", "sirius_token", "client-hash"}},
		},
		{
			name: "AMF ECMA array",
			args: []interface{}{amf0.ECMAArray{
				"0": "G", "1": "account-1", "2": "session-token",
				"3": "1700000000", "4": "sirius_token", "5": "client-hash",
			}},
		},
		{
			name: "map representation",
			args: []interface{}{map[string]interface{}{
				"0": "G", "1": "account-1", "2": "session-token",
				"3": "1700000000", "4": "sirius_token", "5": "client-hash",
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connectType, username, password, timestamp, bySession, hash := conn.parseCredentials(tt.args)
			if connectType != "G" || username != "account-1" || password != "session-token" ||
				timestamp != "1700000000" || bySession != "sirius_token" || hash != "client-hash" {
				t.Fatalf("unexpected global credentials: type=%q user=%q token=%q time=%q mode=%q hash=%q",
					connectType, username, password, timestamp, bySession, hash)
			}
		})
	}
}

func TestParseSceneCredentialsPreservesSiriusTokenAndLineContract(t *testing.T) {
	conn, _ := newGlobalConnectionForTest(t)

	tests := []struct {
		name        string
		args        []interface{}
		wantType    string
		wantLine    int
		wantCharID  int64
	}{
		{
			name: "initial line connection",
			args: []interface{}{[]interface{}{"L", "account-1", "session-token", "1700000000", "sirius_token", float64(3)}},
			wantType: "L", wantLine: 3,
		},
		{
			name: "change line with character",
			args: []interface{}{[]interface{}{"C", "account-1", "session-token", "1700000000", "sirius_token", float64(3), float64(9876)}},
			wantType: "C", wantLine: 3, wantCharID: 9876,
		},
		{
			name: "change line with ECMA array",
			args: []interface{}{amf0.ECMAArray{
				"0": "C", "1": "account-1", "2": "session-token",
				"3": "1700000000", "4": "sirius_token", "5": float64(4), "6": float64(12345),
			}},
			wantType: "C", wantLine: 4, wantCharID: 12345,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connectType, username, password, timestamp, bySession, lineID, characterID := conn.parseSceneCredentials(tt.args)
			if connectType != tt.wantType || username != "account-1" || password != "session-token" ||
				timestamp != "1700000000" || bySession != "sirius_token" ||
				lineID != tt.wantLine || characterID != tt.wantCharID {
				t.Fatalf("unexpected scene credentials: type=%q user=%q token=%q time=%q mode=%q line=%d character=%d",
					connectType, username, password, timestamp, bySession, lineID, characterID)
			}
		})
	}
}
