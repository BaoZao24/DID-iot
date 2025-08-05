// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract IoTDIDAuth {
    struct DIDDocument {
        address controller;      // DID 控制者地址
        string publicKey;       // 公钥
        string authMethod;      // 认证方法
        string endpoint;        // 设备端点
        bool isActive;         // 是否激活
        bytes32[] authTokens;  // 认证令牌列表
    }

    // DID到DID文档的映射
    mapping(string => DIDDocument) private didDocuments;
    
    // 事件定义
    event DIDRegistered(string did, address controller);
    event DIDAuthenticated(string did, bytes32 authToken);
    event AuthTokenAdded(string did, bytes32 authToken);
    event AuthTokenRevoked(string did, bytes32 authToken);

    // 错误定义
    error DIDNotFound();
    error DIDAlreadyExists();
    error NotAuthorized();
    error InvalidAuthToken();

    // 注册DID
    function registerDID(
        string memory did,
        string memory publicKey,
        string memory authMethod,
        string memory endpoint
    ) public {
        if (didDocuments[did].controller != address(0)) {
            revert DIDAlreadyExists();
        }

        didDocuments[did] = DIDDocument({
            controller: msg.sender,
            publicKey: publicKey,
            authMethod: authMethod,
            endpoint: endpoint,
            isActive: true,
            authTokens: new bytes32[](0)
        });

        emit DIDRegistered(did, msg.sender);
    }

    // 添加认证令牌
    function addAuthToken(string memory did, bytes32 authToken) public {
        if (didDocuments[did].controller != msg.sender) {
            revert NotAuthorized();
        }
        
        didDocuments[did].authTokens.push(authToken);
        emit AuthTokenAdded(did, authToken);
    }

    // 撤销认证令牌
    function revokeAuthToken(string memory did, bytes32 authToken) public {
        if (didDocuments[did].controller != msg.sender) {
            revert NotAuthorized();
        }

        bytes32[] storage tokens = didDocuments[did].authTokens;
        for (uint i = 0; i < tokens.length; i++) {
            if (tokens[i] == authToken) {
                tokens[i] = tokens[tokens.length - 1];
                tokens.pop();
                emit AuthTokenRevoked(did, authToken);
                return;
            }
        }
        revert InvalidAuthToken();
    }

    // 验证认证令牌
    function verifyAuthToken(string memory did, bytes32 authToken) public view returns (bool) {
        if (didDocuments[did].controller == address(0)) {
            revert DIDNotFound();
        }

        bytes32[] memory tokens = didDocuments[did].authTokens;
        for (uint i = 0; i < tokens.length; i++) {
            if (tokens[i] == authToken) {
                return true;
            }
        }
        return false;
    }

    // 身份认证
    function authenticate(string memory did, bytes32 authToken) public {
        if (!verifyAuthToken(did, authToken)) {
            revert InvalidAuthToken();
        }
        
        emit DIDAuthenticated(did, authToken);
    }

    // 查询DID文档
    function resolveDID(string memory did) public view returns (
        address controller,
        string memory publicKey,
        string memory authMethod,
        string memory endpoint,
        bool isActive
    ) {
        DIDDocument memory doc = didDocuments[did];
        if (doc.controller == address(0)) {
            revert DIDNotFound();
        }
        
        return (
            doc.controller,
            doc.publicKey,
            doc.authMethod,
            doc.endpoint,
            doc.isActive
        );
    }
}
