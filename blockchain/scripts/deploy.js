const hre = require("hardhat");

async function main() {
  const IoTDID = await hre.ethers.getContractFactory("IoTDID");
  const iotDID = await IoTDID.deploy();
  
  await iotDID.waitForDeployment();
  
  console.log("IoTDID deployed to:", await iotDID.getAddress());
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
