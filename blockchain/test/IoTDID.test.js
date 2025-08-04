const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("IoTDID Contract", function() {
  let IoTDID;
  let iotdid;
  let owner;
  let addr1;

    beforeEach(async function() {
    // 获取合约工厂
    IoTDID = await ethers.getContractFactory("IoTDID");
    // 部署合约
    [owner, addr1] = await ethers.getSigners();
    iotdid = await IoTDID.deploy();
    await iotdid.waitForDeployment();
  });

  describe("DID Registration", function() {
    it("Should register a new DID", async function() {
      const did = "did:iot:123";
      const publicKey = "0x1234567890abcdef";
      const authMethod = "ecdsa-secp256k1";
      const serviceEndpoint = "https://example.com/device";

      await expect(iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint))
        .to.emit(iotdid, "DIDRegistered")
        .withArgs(did, owner.address);
    });

    it("Should reject duplicate DID registration", async function() {
      const did = "did:iot:123";
      const publicKey = "0x1234567890abcdef";
      const authMethod = "ecdsa-secp256k1";
      const serviceEndpoint = "https://example.com/device";

      await iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint);
      
      await expect(iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint))
        .to.be.revertedWith("DID already exists");
    });
  });

  describe("DID Resolution", function() {
    it("Should resolve a registered DID", async function() {
      const did = "did:iot:123";
      const publicKey = "0x1234567890abcdef";
      const authMethod = "ecdsa-secp256k1";
      const serviceEndpoint = "https://example.com/device";

      await iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint);
      const [controller, resolvedPublicKey, resolvedAuthMethod, resolvedEndpoint, isActive] = await iotdid.resolveDID(did);

      expect(resolvedPublicKey).to.equal(publicKey);
      expect(resolvedAuthMethod).to.equal(authMethod);
      expect(controller).to.equal(owner.address);
      expect(isActive).to.equal(true);
    });

    it("Should reject resolution of non-existent DID", async function() {
      const [controller, publicKey, authMethod, endpoint, isActive] = await iotdid.resolveDID("did:iot:notexist");
      expect(isActive).to.equal(false);
    });
  });

  describe("DID Update", function() {
    it("Should update DID document", async function() {
      const did = "did:iot:123";
      const publicKey = "0x1234567890abcdef";
      const newPublicKey = "0xabcdef1234567890";
      const authMethod = "ecdsa-secp256k1";
      const serviceEndpoint = "https://example.com/device";

      await iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint);
      await expect(iotdid.updateDID(did, newPublicKey, authMethod, serviceEndpoint))
        .to.emit(iotdid, "DIDUpdated")
        .withArgs(did, owner.address);

      const doc = await iotdid.resolveDID(did);
      expect(doc.publicKey).to.equal(newPublicKey);
    });

    it("Should reject update by non-controller", async function() {
      const did = "did:iot:123";
      const publicKey = "0x1234567890abcdef";
      const authMethod = "ecdsa-secp256k1";
      const serviceEndpoint = "https://example.com/device";

      await iotdid.registerDID(did, publicKey, authMethod, serviceEndpoint);
      
      await expect(iotdid.connect(addr1).updateDID(did, "0xnewkey", authMethod, serviceEndpoint))
        .to.be.revertedWith("Not authorized to update this DID");
    });
  });
});
