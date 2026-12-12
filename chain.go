package monerium

// Chain is a blockchain as named by the Monerium API, such as "ethereum" or
// "gnosis". The set is open: chains Monerium adds later decode and pass
// through unchanged, so keep a default branch when switching on a Chain.
// The sandbox environment accepts only testnet names and production only
// mainnet names. The constants reflect the Monerium OpenAPI spec as of
// 2026-12-11.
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
