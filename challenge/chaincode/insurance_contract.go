package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type InsuranceContract struct {
	contractapi.Contract
}

type Claim struct {
	ClaimID      string `json:"claimID"`
	PolicyHolder string `json:"policyHolder"`
	Amount       int    `json:"amount"`
	Status       string `json:"status"`
}

func (s *InsuranceContract) SubmitClaim(ctx contractapi.TransactionContextInterface, id string, holder string, amount int) error {

	claim := Claim{
		ClaimID:      id,
		PolicyHolder: holder,
		Amount:       amount,
		Status:       "Submitted",
	}

	claimJSON, err := json.Marshal(claim)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, claimJSON)
}

func (s *InsuranceContract) ApproveClaim(ctx contractapi.TransactionContextInterface, id string) error {

	claimJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return err
	}

	if claimJSON == nil {
		return fmt.Errorf("claim does not exist")
	}

	var claim Claim
	_ = json.Unmarshal(claimJSON, &claim)

	claim.Status = "Approved"

	newClaimJSON, _ := json.Marshal(claim)

	return ctx.GetStub().PutState(id, newClaimJSON)
}

func (s *InsuranceContract) GetClaim(ctx contractapi.TransactionContextInterface, id string) (*Claim, error) {

	claimJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, err
	}

	if claimJSON == nil {
		return nil, fmt.Errorf("claim does not exist")
	}

	var claim Claim
	_ = json.Unmarshal(claimJSON, &claim)

	return &claim, nil
}