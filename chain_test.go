package monerium

import "testing"

func TestChainFromID(t *testing.T) {
	tests := []struct {
		id     int64
		want   Chain
		wantOK bool
	}{
		{1, ChainEthereum, true},
		{11155111, ChainSepolia, true},
		{100, ChainGnosis, true},
		{10200, ChainChiado, true},
		{137, ChainPolygon, true},
		{80002, ChainAmoy, true},
		{42161, ChainArbitrum, true},
		{421614, ChainArbitrumSepolia, true},
		{59144, ChainLinea, true},
		{59141, ChainLineaSepolia, true},
		{8453, ChainBase, true},
		{84532, ChainBaseSepolia, true},
		{534352, ChainScroll, true},
		{534351, ChainScrollSepolia, true},
		{0, "", false},
		{-1, "", false},
		{500, "", false},
		{999999999, "", false},
	}
	for _, tt := range tests {
		got, ok := ChainFromID(tt.id)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("ChainFromID(%d) = (%q, %v), want (%q, %v)", tt.id, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestChainProductionEquivalent(t *testing.T) {
	tests := []struct {
		chain  Chain
		want   Chain
		wantOK bool
	}{
		{ChainSepolia, ChainEthereum, true},
		{ChainChiado, ChainGnosis, true},
		{ChainAmoy, ChainPolygon, true},
		{ChainArbitrumSepolia, ChainArbitrum, true},
		{ChainLineaSepolia, ChainLinea, true},
		{ChainBaseSepolia, ChainBase, true},
		{ChainScrollSepolia, ChainScroll, true},
		{ChainGrand, ChainNoble, true},
		{ChainEthereum, ChainEthereum, true},
		{ChainGnosis, ChainGnosis, true},
		{ChainPolygon, ChainPolygon, true},
		{ChainArbitrum, ChainArbitrum, true},
		{ChainLinea, ChainLinea, true},
		{ChainBase, ChainBase, true},
		{ChainScroll, ChainScroll, true},
		{ChainNoble, ChainNoble, true},
		{"zksync", "", false},
		{"", "", false},
		{"Ethereum", "", false},
	}
	for _, tt := range tests {
		got, ok := tt.chain.ProductionEquivalent()
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("Chain(%q).ProductionEquivalent() = (%q, %v), want (%q, %v)", tt.chain, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestChainSandboxEquivalent(t *testing.T) {
	tests := []struct {
		chain  Chain
		want   Chain
		wantOK bool
	}{
		{ChainEthereum, ChainSepolia, true},
		{ChainGnosis, ChainChiado, true},
		{ChainPolygon, ChainAmoy, true},
		{ChainArbitrum, ChainArbitrumSepolia, true},
		{ChainLinea, ChainLineaSepolia, true},
		{ChainBase, ChainBaseSepolia, true},
		{ChainScroll, ChainScrollSepolia, true},
		{ChainNoble, ChainGrand, true},
		{ChainSepolia, ChainSepolia, true},
		{ChainChiado, ChainChiado, true},
		{ChainAmoy, ChainAmoy, true},
		{ChainArbitrumSepolia, ChainArbitrumSepolia, true},
		{ChainLineaSepolia, ChainLineaSepolia, true},
		{ChainBaseSepolia, ChainBaseSepolia, true},
		{ChainScrollSepolia, ChainScrollSepolia, true},
		{ChainGrand, ChainGrand, true},
		{"zksync", "", false},
		{"", "", false},
		{"Ethereum", "", false},
	}
	for _, tt := range tests {
		got, ok := tt.chain.SandboxEquivalent()
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("Chain(%q).SandboxEquivalent() = (%q, %v), want (%q, %v)", tt.chain, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestChainEquivalentRoundTrip(t *testing.T) {
	if len(chainPairs) != 8 {
		t.Fatalf("len(chainPairs) = %d, want 8", len(chainPairs))
	}
	for _, pair := range chainPairs {
		sandbox, ok := pair.production.SandboxEquivalent()
		if !ok {
			t.Fatalf("Chain(%q).SandboxEquivalent() ok = false", pair.production)
		}
		production, ok := sandbox.ProductionEquivalent()
		if production != pair.production || !ok {
			t.Errorf("round trip of %q = (%q, %v), want (%q, true)", pair.production, production, ok, pair.production)
		}
	}
}
