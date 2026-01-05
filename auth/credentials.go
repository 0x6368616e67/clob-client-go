package auth

// ApiKeyCreds represents API key credentials for L2 authentication
type ApiKeyCreds struct {
	Key       string `json:"apiKey"`
	Secret    string `json:"secret"`
	Passphrase string `json:"passphrase"`
}

// SignatureType represents the type of signature for signing
type SignatureType int

const (
	SignatureTypeEOA            SignatureType = 0
	SignatureTypePolyProxy      SignatureType = 1
	SignatureTypePolyGnosisSafe SignatureType = 2
)

// Signer is an interface for signing operations
type Signer interface {
	GetAddress() string
	Sign(data []byte) ([]byte, error)
	SignTypedData(domainHash, dataHash []byte) ([]byte, error)
	IsConnected() bool
}
