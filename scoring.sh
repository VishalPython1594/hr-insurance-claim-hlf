#!/usr/bin/env bash

cd ~/challenge/test-network

source ./scripts/setOrgPeerContext.sh 1
export FABRIC_CFG_PATH=${PWD}/configtx

echo "Submitting claim..."

peer chaincode invoke -o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n insurancecc \
--peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
--peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
-c '{"Args":["SubmitClaim","claim1","Rahul","5000"]}' > /dev/null 2>&1

sleep 5

echo "Approving claim..."

peer chaincode invoke -o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n insurancecc \
--peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
--peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
-c '{"Args":["ApproveClaim","claim1"]}' > /dev/null 2>&1

sleep 5

echo "Checking claim status..."

peer chaincode query -C mychannel -n insurancecc \
-c '{"Args":["GetClaim","claim1"]}' > result.txt 2>&1

if grep -q "Approved" result.txt; then
  echo "PASS"
  exit 0
else
  echo "FAIL"
  exit 1
fi