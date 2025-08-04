const { expect } = require("chai");
const { ethers } = require("hardhat");
const { loadFixture } = require("@nomicfoundation/hardhat-network-helpers");

describe("DID System Integration Test", function() {
  async function deployDIDFixture() {
    const [owner, device] = await ethers.getSigners();
    
    const IoTDID = await ethers.getContractFactory("IoTDID");
    const iotdid = await IoTDID.deploy();
    await iotdid.waitForDeployment();

    return { iotdid, owner, device };
  }

  it("Should complete full DID lifecycle", async function() {
    const { iotdid, owner, device } = await loadFixture(deployDIDFixture);
    
    // 1. Register DID
    const did = "did:iot:device123";
    const publicKey = "0x1234567890abcdef";
    const authMethod = "ecdsa-secp256k1";
    const endpoint = "https://device.example.com";
    
    await expect(iotdid.connect(device).registerDID(did, publicKey, authMethod, endpoint))
      .to.emit(iotdid, "DIDRegistered")
      .withArgs(did, device.address);

    // 2. Resolve DID
    const [controller, resolvedKey, resolvedMethod, resolvedEndpoint, isActive] = await iotdid.resolveDID(did);
    expect(controller).to.equal(device.address);
    expect(resolvedKey).to.equal(publicKey);
    expect(isActive).to.equal(true);

    // 3. Update DID
    const newKey = "0xabcdef1234567890";
    await expect(iotdid.connect(device).updateDID(did, newKey, authMethod, endpoint))
      .to.emit(iotdid, "DIDUpdated")
      .withArgs(did, device.address);

    // 4. Verify update
    const [_, updatedKey] = await iotdid.resolveDID(did);
    expect(updatedKey).to.equal(newKey);

    // 5. Deactivate DID
    await expect(iotdid.connect(device).deactivateDID(did))
      .to.emit(iotdid, "DIDDeactivated")
      .withArgs(did, device.address);

    // 6. Verify deactivation
    const [,,, __, activeStatus] = await iotdid.resolveDID(did);
    expect(activeStatus).to.equal(false);
  });

  it("Should reject unauthorized DID operations", async function() {
    const { iotdid, owner, device } = await loadFixture(deployDIDFixture);
    
    const did = "did:iot:device456";
    const publicKey = "0x1234567890abcdef";
    const authMethod = "ecdsa-secp256k1";
    const endpoint = "https://device.example.com";
    
    // Register by device
    await iotdid.connect(device).registerDID(did, publicKey, authMethod, endpoint);

    // Attempt update by non-owner
    await expect(
      iotdid.connect(owner).updateDID(did, "0xnewkey", authMethod, endpoint)
    ).to.be.revertedWith("Not authorized to update this DID");

    // Attempt deactivate by non-owner
    await expect(
      iotdid.connect(owner).deactivateDID(did)
    ).to.be.revertedWith("Not authorized to deactivate this DID");
  });
});
