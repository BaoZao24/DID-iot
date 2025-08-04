package utils

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type BlockchainClient struct {
	Client       *ethclient.Client
	Contract     *IoTDIDRegistry
	PrivateKey   string
	ChainID      *big.Int
	ContractAddr common.Address
}

// Default configuration constants
const (
	defaultRPCURL     = "http://localhost:8545"
	defaultContract   = "0x5FbDB2315678afecb367f032d93F642f64180aa3"
	defaultPrivateKey = "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
)

// NewBlockchainClient 创建区块链客户端
func NewBlockchainClient(rpcURL, contractAddr, privateKey string) (*BlockchainClient, error) {
	// Set defaults if empty
	if rpcURL == "" {
		rpcURL = defaultRPCURL
	}
	if contractAddr == "" {
		contractAddr = defaultContract
	}
	if privateKey == "" {
		privateKey = defaultPrivateKey
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum client: %v", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %v", err)
	}

	contractAddress := common.HexToAddress(contractAddr)
	contract, err := NewIoTDIDRegistry(contractAddress, client)
	if err != nil {
		return nil, fmt.Errorf("failed to instantiate contract: %v", err)
	}

	return &BlockchainClient{
		Client:       client,
		Contract:     contract,
		PrivateKey:   privateKey,
		ChainID:      chainID,
		ContractAddr: contractAddress,
	}, nil
}

// RegisterDID 注册DID到区块链
func (bc *BlockchainClient) RegisterDID(did, publicKey, authMethod string) (*types.Transaction, error) {
	auth, err := bc.getAuth()
	if err != nil {
		return nil, err
	}

	return bc.Contract.RegisterDID(auth, did, publicKey, authMethod)
}

// ResolveDID 解析DID文档
func (bc *BlockchainClient) ResolveDID(did string) (DIDDocument, error) {
	result, err := bc.Contract.ResolveDID(nil, did)
	if err != nil {
		return DIDDocument{}, err
	}
	return DIDDocument{
		DID:        result.Did,
		PublicKey:  result.PublicKey,
		AuthMethod: result.AuthMethod,
		Controller: result.Controller,
		Created:    result.Created,
		Updated:    result.Updated,
		IsActive:   result.IsActive,
	}, nil
}

// UpdateDID 更新DID文档
func (bc *BlockchainClient) UpdateDID(did, publicKey, authMethod string) (*types.Transaction, error) {
	auth, err := bc.getAuth()
	if err != nil {
		return nil, err
	}

	return bc.Contract.UpdateDID(auth, did, publicKey, authMethod)
}

// getAuth 获取交易授权
func (bc *BlockchainClient) getAuth() (*bind.TransactOpts, error) {
	privateKey, err := crypto.HexToECDSA(bc.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, bc.ChainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %v", err)
	}

	return auth, nil
}

// DIDDocument moved to types.go
