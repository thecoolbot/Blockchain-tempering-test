package main

import (
	"fmt"

	"assignment01bca/assignment01bca"
)

// NOTE: Replace "YourRollNo" and the roll-related constants with your actual roll number
// before submitting.

const (
	rollNo          = "22i-1765" // your actual roll number
	lastThreeDigits = "765"      // last 3 digits of your roll number
	// digits in 22i-1765 are: 2,2,1,7,6,5 => sum = 23
	sumOfRollDigits = 23 // nonce for the genesis block
)

func main() {
	fmt.Println("=== Simple Blockchain Demo (Assignment 01) ===")

	// 1. Create Genesis Block
	genesisTransaction := "Genesis Block - " + rollNo
	genesisNonce := sumOfRollDigits
	genesisPreviousHash := "0" // no previous block

	genesisBlock := assignment01bca.NewBlock(genesisTransaction, genesisNonce, genesisPreviousHash)

	// 2. Create at least 2 more blocks.
	// Make sure at least one transaction contains the last 3 digits of your roll number.
	block1Transaction := "Alice pays Bob " + lastThreeDigits
	block1Nonce := 42
	block1PreviousHash := genesisBlock.Hash
	block1 := assignment01bca.NewBlock(block1Transaction, block1Nonce, block1PreviousHash)

	block2Transaction := "Bob pays Charlie"
	block2Nonce := 7
	block2PreviousHash := block1.Hash
	_ = assignment01bca.NewBlock(block2Transaction, block2Nonce, block2PreviousHash)

	// 3. Print the blockchain.
	fmt.Println("\n--- Initial Blockchain ---")
	assignment01bca.ListBlocks()

	// 4. Verify the blockchain (should succeed).
	fmt.Println("\n--- Verifying Blockchain (before tampering) ---")
	assignment01bca.VerifyChain()

	// 5. Tamper with Block 1 using ChangeBlock().
	fmt.Println("\n--- Tampering with Block 1 transaction ---")
	assignment01bca.ChangeBlock(block1, "Tampered transaction!")

	// 6. Print blockchain again to show the tampered data.
	fmt.Println("\n--- Blockchain After Tampering ---")
	assignment01bca.ListBlocks()

	// 7. Run VerifyChain() again to show failure.
	fmt.Println("\n--- Verifying Blockchain (after tampering) ---")
	assignment01bca.VerifyChain()
}

