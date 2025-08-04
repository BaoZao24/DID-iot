// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package utils

import (
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// IoTDIDRegistryABI is the input ABI used to generate the binding from.
const IoTDIDRegistryABI = `[{"inputs":[],"stateMutability":"nonpayable","type":"constructor"},{"inputs":[{"internalType":"string","name":"did","type":"string"},{"internalType":"string","name":"publicKey","type":"string"},{"internalType":"string","name":"authMethod","type":"string"}],"name":"RegisterDID","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"string","name":"did","type":"string"}],"name":"ResolveDID","outputs":[{"components":[{"internalType":"string","name":"did","type":"string"},{"internalType":"string","name":"publicKey","type":"string"},{"internalType":"string","name":"authMethod","type":"string"},{"internalType":"address","name":"controller","type":"address"},{"internalType":"uint64","name":"created","type":"uint64"},{"internalType":"uint64","name":"updated","type":"uint64"},{"internalType":"bool","name":"isActive","type":"bool"}],"internalType":"struct IoTDIDRegistry.DIDDocument","name":"","type":"tuple"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"string","name":"did","type":"string"},{"internalType":"string","name":"publicKey","type":"string"},{"internalType":"string","name":"authMethod","type":"string"}],"name":"UpdateDID","outputs":[],"stateMutability":"nonpayable","type":"function"}]`

// IoTDIDRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IoTDIDRegistryRaw struct {
	Contract *IoTDIDRegistry // Generic contract binding to access the raw methods on
}

// IoTDIDRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IoTDIDRegistryCallerRaw struct {
	Contract *IoTDIDRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// IoTDIDRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IoTDIDRegistryTransactorRaw struct {
	Contract *IoTDIDRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// IoTDIDRegistry is an auto generated Go binding around an Ethereum contract.
type IoTDIDRegistry struct {
	IoTDIDRegistryCaller     // Read-only binding to the contract
	IoTDIDRegistryTransactor // Write-only binding to the contract
	IoTDIDRegistryFilterer   // Log filterer for contract events
}

// IoTDIDRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IoTDIDRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IoTDIDRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IoTDIDRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IoTDIDRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IoTDIDRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IoTDIDRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IoTDIDRegistrySession struct {
	Contract     *IoTDIDRegistry   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IoTDIDRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IoTDIDRegistryCallerSession struct {
	Contract *IoTDIDRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// IoTDIDRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IoTDIDRegistryTransactorSession struct {
	Contract     *IoTDIDRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// NewIoTDIDRegistry creates a new instance of IoTDIDRegistry, bound to a specific deployed contract.
func NewIoTDIDRegistry(address common.Address, backend bind.ContractBackend) (*IoTDIDRegistry, error) {
	contract, err := bindIoTDIDRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IoTDIDRegistry{IoTDIDRegistryCaller: IoTDIDRegistryCaller{contract: contract}, IoTDIDRegistryTransactor: IoTDIDRegistryTransactor{contract: contract}, IoTDIDRegistryFilterer: IoTDIDRegistryFilterer{contract: contract}}, nil
}

// bindIoTDIDRegistry binds a generic wrapper to an already deployed contract.
func bindIoTDIDRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(IoTDIDRegistryABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IoTDIDRegistry *IoTDIDRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IoTDIDRegistry.Contract.IoTDIDRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IoTDIDRegistry *IoTDIDRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IoTDIDRegistry.Contract.IoTDIDRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IoTDIDRegistry *IoTDIDRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IoTDIDRegistry.Contract.IoTDIDRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IoTDIDRegistry *IoTDIDRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IoTDIDRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IoTDIDRegistry *IoTDIDRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IoTDIDRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IoTDIDRegistry *IoTDIDRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IoTDIDRegistry.Contract.contract.Transact(opts, method, params...)
}

// RegisterDID is a paid mutator transaction binding the contract method 0x12345678.
func (_IoTDIDRegistry *IoTDIDRegistryTransactor) RegisterDID(opts *bind.TransactOpts, did string, publicKey string, authMethod string) (*types.Transaction, error) {
	return _IoTDIDRegistry.contract.Transact(opts, "RegisterDID", did, publicKey, authMethod)
}

// ResolveDID is a free data retrieval call binding the contract method 0x87654321.
func (_IoTDIDRegistry *IoTDIDRegistryCaller) ResolveDID(opts *bind.CallOpts, did string) (struct {
	Did        string
	PublicKey  string
	AuthMethod string
	Controller common.Address
	Created    uint64
	Updated    uint64
	IsActive   bool
}, error) {
	var result []interface{}
	err := _IoTDIDRegistry.contract.Call(opts, &result, "ResolveDID", did)
	if err != nil {
		return struct {
			Did        string
			PublicKey  string
			AuthMethod string
			Controller common.Address
			Created    uint64
			Updated    uint64
			IsActive   bool
		}{}, err
	}

	return struct {
		Did        string
		PublicKey  string
		AuthMethod string
		Controller common.Address
		Created    uint64
		Updated    uint64
		IsActive   bool
	}{
		Did:        result[0].(string),
		PublicKey:  result[1].(string),
		AuthMethod: result[2].(string),
		Controller: result[3].(common.Address),
		Created:    result[4].(uint64),
		Updated:    result[5].(uint64),
		IsActive:   result[6].(bool),
	}, nil
}

// UpdateDID is a paid mutator transaction binding the contract method 0xabcdef12.
func (_IoTDIDRegistry *IoTDIDRegistryTransactor) UpdateDID(opts *bind.TransactOpts, did string, publicKey string, authMethod string) (*types.Transaction, error) {
	return _IoTDIDRegistry.contract.Transact(opts, "UpdateDID", did, publicKey, authMethod)
}

// IoTDIDRegistryIterator is returned from FilterLogs and is used to iterate over the raw logs.
// DIDDocument moved to types.go
