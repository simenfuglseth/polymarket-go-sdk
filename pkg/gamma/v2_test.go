package gamma

import (
	"encoding/json"
	"testing"
)

func TestMarketV2UnmarshalAndParsedTokens(t *testing.T) {
	raw := `{
		"id": "7487452",
		"slug": "btc-updown-5m-1796158500",
		"version": "v2",
		"conditionId": "0x019c95532a1c280ae5f063e59723d513e5000000000000000000000000000000",
		"clobTokenIds": "[\"111\", \"222\"]",
		"positionIds": ["728971593004638639207275774067118459020027905294318963551864434888926035968", "728971593004638639207275774067118459020027905294318963551864434888926035969"],
		"outcomes": "[\"Up\", \"Down\"]",
		"resolutionStatus": "active",
		"negRisk": false
	}`

	var m Market
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m.Version != "v2" {
		t.Fatalf("Version = %q, want v2", m.Version)
	}
	if m.ResolutionStatus != "active" {
		t.Fatalf("ResolutionStatus = %q, want active", m.ResolutionStatus)
	}
	if len(m.PositionIds) != 2 {
		t.Fatalf("PositionIds len = %d, want 2", len(m.PositionIds))
	}

	toks := m.ParsedTokens()
	if len(toks) != 2 {
		t.Fatalf("ParsedTokens len = %d, want 2", len(toks))
	}
	if toks[0].TokenID != m.PositionIds[0] || toks[0].Outcome != "Up" {
		t.Fatalf("toks[0] = %+v, want positionId[0]/Up", toks[0])
	}
	if toks[1].TokenID != m.PositionIds[1] || toks[1].Outcome != "Down" {
		t.Fatalf("toks[1] = %+v, want positionId[1]/Down", toks[1])
	}
}
