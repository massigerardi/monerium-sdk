package monerium

// Chain is a blockchain as named by the Monerium API, such as "ethereum" or
// "gnosis". The set is open: chains Monerium adds later decode and pass
// through unchanged, so keep a default branch when switching on a Chain.
// The sandbox environment accepts only testnet names and production only
// mainnet names. The constants reflect the Monerium OpenAPI spec as of
// 2026-12-11. Use [ChainFromID], [Chain.ProductionEquivalent] and
// [Chain.SandboxEquivalent] to move between chain IDs, sandbox chains and
// production chains; the SDK never converts a Chain on its own.
type Chain string

// Mainnet chains, accepted by the production environment.
const (
	// ChainEthereum is Ethereum mainnet.
	ChainEthereum Chain = "ethereum"
	// ChainGnosis is Gnosis Chain mainnet.
	ChainGnosis Chain = "gnosis"
	// ChainPolygon is Polygon PoS mainnet.
	ChainPolygon Chain = "polygon"
	// ChainArbitrum is Arbitrum One mainnet.
	ChainArbitrum Chain = "arbitrum"
	// ChainLinea is Linea mainnet.
	ChainLinea Chain = "linea"
	// ChainBase is Base mainnet.
	ChainBase Chain = "base"
	// ChainScroll is Scroll mainnet.
	ChainScroll Chain = "scroll"
	// ChainNoble is Noble mainnet.
	ChainNoble Chain = "noble"
)

// Testnet chains, accepted by the sandbox environment.
const (
	// ChainSepolia is the Ethereum Sepolia testnet.
	ChainSepolia Chain = "sepolia"
	// ChainChiado is the Gnosis Chiado testnet.
	ChainChiado Chain = "chiado"
	// ChainAmoy is the Polygon Amoy testnet.
	ChainAmoy Chain = "amoy"
	// ChainArbitrumSepolia is the Arbitrum Sepolia testnet.
	ChainArbitrumSepolia Chain = "arbitrumsepolia"
	// ChainLineaSepolia is the Linea Sepolia testnet.
	ChainLineaSepolia Chain = "lineasepolia"
	// ChainBaseSepolia is the Base Sepolia testnet.
	ChainBaseSepolia Chain = "basesepolia"
	// ChainScrollSepolia is the Scroll Sepolia testnet.
	ChainScrollSepolia Chain = "scrollsepolia"
	// ChainGrand is the Noble Grand testnet.
	ChainGrand Chain = "grand"
)

// chainPair is a production chain, its sandbox counterpart and their EVM
// chain IDs. An ID of 0 means the chain has no EVM chain ID.
type chainPair struct {
	production   Chain
	sandbox      Chain
	productionID int64
	sandboxID    int64
}

// chainPairs is the single source of truth for the chain helpers.
var chainPairs = []chainPair{
	{ChainEthereum, ChainSepolia, 1, 11155111},
	{ChainGnosis, ChainChiado, 100, 10200},
	{ChainPolygon, ChainAmoy, 137, 80002},
	{ChainArbitrum, ChainArbitrumSepolia, 42161, 421614},
	{ChainLinea, ChainLineaSepolia, 59144, 59141},
	{ChainBase, ChainBaseSepolia, 8453, 84532},
	{ChainScroll, ChainScrollSepolia, 534352, 534351},
	{ChainNoble, ChainGrand, 0, 0},
}

// ChainFromID returns the mainnet or testnet chain with the EVM chain ID id,
// for example 1 for [ChainEthereum] and 11155111 for [ChainSepolia]. It
// returns false for IDs it doesn't know. Noble and Grand have no EVM chain
// ID, so it never returns [ChainNoble] or [ChainGrand]. It is a pure lookup
// with no network I/O, and the SDK never applies it on its own.
func ChainFromID(id int64) (Chain, bool) {
	if id <= 0 {
		return "", false
	}
	for _, pair := range chainPairs {
		if pair.productionID == id {
			return pair.production, true
		}
		if pair.sandboxID == id {
			return pair.sandbox, true
		}
	}
	return "", false
}

// ProductionEquivalent returns the mainnet chain for c: the paired production
// chain for a sandbox chain, such as [ChainEthereum] for [ChainSepolia], or c
// itself for a production chain. It returns false for chains it doesn't know,
// including names in a different case. It is a pure lookup with no network
// I/O, and the SDK never applies it on its own.
func (c Chain) ProductionEquivalent() (Chain, bool) {
	pair, ok := findChainPair(c)
	if !ok {
		return "", false
	}
	return pair.production, true
}

// SandboxEquivalent returns the testnet chain for c: the paired sandbox chain
// for a production chain, such as [ChainSepolia] for [ChainEthereum], or c
// itself for a sandbox chain. It returns false for chains it doesn't know,
// including names in a different case. It is a pure lookup with no network
// I/O, and the SDK never applies it on its own.
func (c Chain) SandboxEquivalent() (Chain, bool) {
	pair, ok := findChainPair(c)
	if !ok {
		return "", false
	}
	return pair.sandbox, true
}

// findChainPair returns the pair that holds c on either side.
func findChainPair(c Chain) (chainPair, bool) {
	for _, pair := range chainPairs {
		if pair.production == c || pair.sandbox == c {
			return pair, true
		}
	}
	return chainPair{}, false
}
