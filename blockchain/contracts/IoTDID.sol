// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract IoTDID {
    struct DIDDocument {
        address controller;
        string publicKey;
        string authentication;
        string serviceEndpoint;
        bool active;
    }

    mapping(string => DIDDocument) public didDocuments;

    event DIDRegistered(string indexed did, address indexed controller);
    event DIDUpdated(string indexed did, address indexed controller);
    event DIDDeactivated(string indexed did, address indexed controller);

    function registerDID(
        string memory did,
        string memory publicKey,
        string memory authentication,
        string memory serviceEndpoint
    ) external {
        require(bytes(did).length > 0, "DID cannot be empty");
        require(bytes(didDocuments[did].publicKey).length == 0, "DID already exists");
        require(bytes(publicKey).length > 0, "Public key cannot be empty");

        didDocuments[did] = DIDDocument({
            controller: msg.sender,
            publicKey: publicKey,
            authentication: authentication,
            serviceEndpoint: serviceEndpoint,
            active: true
        });

        emit DIDRegistered(did, msg.sender);
    }

    function updateDID(
        string memory did,
        string memory publicKey,
        string memory authentication,
        string memory serviceEndpoint
    ) external {
        require(didDocuments[did].controller == msg.sender, "Not authorized to update this DID");
        require(didDocuments[did].active, "DID is not active");

        didDocuments[did].publicKey = publicKey;
        didDocuments[did].authentication = authentication;
        didDocuments[did].serviceEndpoint = serviceEndpoint;

        emit DIDUpdated(did, msg.sender);
    }

    function deactivateDID(string memory did) external {
        require(didDocuments[did].controller == msg.sender, "Not authorized to deactivate this DID");
        require(didDocuments[did].active, "DID is already deactivated");

        didDocuments[did].active = false;
        emit DIDDeactivated(did, msg.sender);
    }

    function resolveDID(string memory did) external view returns (
        address controller,
        string memory publicKey,
        string memory authentication,
        string memory serviceEndpoint,
        bool active
    ) {
        DIDDocument memory doc = didDocuments[did];
        return (
            doc.controller,
            doc.publicKey,
            doc.authentication,
            doc.serviceEndpoint,
            doc.active
        );
    }

    function isValidDID(string memory did) external view returns (bool) {
        return didDocuments[did].active;
    }
}
