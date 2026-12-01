package clob

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"

	"github.com/GoPolymarket/polymarket-go-sdk/v2/pkg/auth"
	"github.com/GoPolymarket/polymarket-go-sdk/v2/pkg/clob/clobtypes"
	"github.com/GoPolymarket/polymarket-go-sdk/v2/pkg/types"
)

func TestExchangeDomainForOrder(t *testing.T) {
	cases := []struct {
		name     string
		order    *clobtypes.Order
		wantAddr string
		wantVer  string
	}{
		{
			name:     "v1_binary",
			order:    &clobtypes.Order{},
			wantAddr: ExchangeV2Address,
			wantVer:  "2",
		},
		{
			name:     "v1_negrisk",
			order:    &clobtypes.Order{NegRisk: true},
			wantAddr: NegRiskExchangeV2Address,
			wantVer:  "2",
		},
		{
			name:     "v2_binary",
			order:    &clobtypes.Order{ExchangeV3: true},
			wantAddr: ExchangeV3Address,
			wantVer:  "3",
		},
		{
			name:     "v2_negrisk_uses_exchange_v3",
			order:    &clobtypes.Order{ExchangeV3: true, NegRisk: true},
			wantAddr: ExchangeV3Address,
			wantVer:  "3",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			addr, ver := exchangeDomainForOrder(tc.order)
			if addr != tc.wantAddr || ver != tc.wantVer {
				t.Fatalf("exchangeDomainForOrder() = (%q, %q), want (%q, %q)", addr, ver, tc.wantAddr, tc.wantVer)
			}
		})
	}
}

func TestSignOrderExchangeV3DiffersFromV2(t *testing.T) {
	signer, err := auth.NewPrivateKeySigner("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", 137)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	sigType := int(auth.SignatureEOA)
	baseOrder := func(exchangeV3 bool) *clobtypes.Order {
		return &clobtypes.Order{
			Salt:          types.U256{Int: big.NewInt(42)},
			Maker:         signer.Address(),
			Signer:        signer.Address(),
			TokenID:       types.U256{Int: big.NewInt(123456)},
			MakerAmount:   types.Decimal(decimal.RequireFromString("5000000")),
			TakerAmount:   types.Decimal(decimal.RequireFromString("10000000")),
			Side:          "BUY",
			SignatureType: &sigType,
			Timestamp:     1796158500000,
			ExchangeV3:    exchangeV3,
		}
	}

	v2Signed, err := SignOrder(signer, &auth.APIKey{Key: "k"}, baseOrder(false))
	if err != nil {
		t.Fatalf("sign v2 order: %v", err)
	}
	v3Signed, err := SignOrder(signer, &auth.APIKey{Key: "k"}, baseOrder(true))
	if err != nil {
		t.Fatalf("sign v3 order: %v", err)
	}
	if v2Signed.Signature == v3Signed.Signature {
		t.Fatalf("expected distinct signatures for ExchangeV2 vs ExchangeV3, both were %s", v2Signed.Signature)
	}

	sepV2 := poly1271ExchangeDomainSeparator(common.HexToAddress(ExchangeV2Address), "2", 137)
	sepV3 := poly1271ExchangeDomainSeparator(common.HexToAddress(ExchangeV3Address), "3", 137)
	if bytes.Equal(sepV2, sepV3) {
		t.Fatalf("expected distinct POLY_1271 domain separators for V2 vs V3")
	}
}
