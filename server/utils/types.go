package utils

import "github.com/ethereum/go-ethereum/common"

// DIDDocument defines the structure for IoT device identity documents
type DIDDocument struct {
	DID        string
	PublicKey  string
	AuthMethod string
	Controller common.Address
	Created    uint64
	Updated    uint64
	IsActive   bool
}
