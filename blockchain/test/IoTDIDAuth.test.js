const { expect } = require("chai");
const { ethers } = require("hardhat");
const { loadFixture } = require("@nomicfoundation/hardhat-network-helpers");

describe("IoTDIDAuth", function() {
    async function deployDIDAuthFixture() {
        const [owner, device] = await ethers.getSigners();
        
        const IoTDIDAuth = await ethers.getContractFactory("IoTDIDAuth");
        const auth = await IoTDIDAuth.deploy();
        await auth.waitForDeployment();

        // 测试数据
        const did = "did:iot:device123";
        const publicKey = "0x1234567890abcdef";
        const authMethod = "ecdsa-secp256k1";
        const endpoint = "https://device.example.com";
        const authToken = ethers.keccak256(ethers.toUtf8Bytes("secret-token"));

        return { auth, owner, device, did, publicKey, authMethod, endpoint, authToken };
    }

    describe("DID Registration and Authentication", function() {
        it("Should register a DID and add auth token", async function() {
            const { auth, device, did, publicKey, authMethod, endpoint, authToken } = await loadFixture(deployDIDAuthFixture);

            // 注册 DID
            await expect(auth.connect(device).registerDID(did, publicKey, authMethod, endpoint))
                .to.emit(auth, "DIDRegistered")
                .withArgs(did, device.address);

            // 添加认证令牌
            await expect(auth.connect(device).addAuthToken(did, authToken))
                .to.emit(auth, "AuthTokenAdded")
                .withArgs(did, authToken);

            // 验证认证令牌
            expect(await auth.verifyAuthToken(did, authToken)).to.be.true;
        });

        it("Should authenticate with valid token", async function() {
            const { auth, device, did, publicKey, authMethod, endpoint, authToken } = await loadFixture(deployDIDAuthFixture);

            // 注册并添加令牌
            await auth.connect(device).registerDID(did, publicKey, authMethod, endpoint);
            await auth.connect(device).addAuthToken(did, authToken);

            // 进行认证
            await expect(auth.connect(device).authenticate(did, authToken))
                .to.emit(auth, "DIDAuthenticated")
                .withArgs(did, authToken);
        });

        it("Should fail with invalid token", async function() {
            const { auth, device, did, publicKey, authMethod, endpoint } = await loadFixture(deployDIDAuthFixture);
            const invalidToken = ethers.keccak256(ethers.toUtf8Bytes("wrong-token"));

            // 注册 DID
            await auth.connect(device).registerDID(did, publicKey, authMethod, endpoint);

            // 尝试使用无效令牌认证
            await expect(auth.authenticate(did, invalidToken))
                .to.be.revertedWithCustomError(auth, "InvalidAuthToken");
        });

        it("Should revoke auth token", async function() {
            const { auth, device, did, publicKey, authMethod, endpoint, authToken } = await loadFixture(deployDIDAuthFixture);

            // 注册并添加令牌
            await auth.connect(device).registerDID(did, publicKey, authMethod, endpoint);
            await auth.connect(device).addAuthToken(did, authToken);

            // 撤销令牌
            await expect(auth.connect(device).revokeAuthToken(did, authToken))
                .to.emit(auth, "AuthTokenRevoked")
                .withArgs(did, authToken);

            // 验证令牌已被撤销
            expect(await auth.verifyAuthToken(did, authToken)).to.be.false;
        });

        it("Should reject unauthorized token operations", async function() {
            const { auth, owner, device, did, publicKey, authMethod, endpoint, authToken } = await loadFixture(deployDIDAuthFixture);

            // 注册 DID
            await auth.connect(device).registerDID(did, publicKey, authMethod, endpoint);

            // 尝试使用非控制者账户添加令牌
            await expect(auth.connect(owner).addAuthToken(did, authToken))
                .to.be.revertedWithCustomError(auth, "NotAuthorized");
        });
    });
});
