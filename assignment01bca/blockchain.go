package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// block represents a single block in the blockchain.
type block struct {
	Index        int
	Timestamp    time.Time
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
}

// blockchain is an in-memory slice that stores all blocks.
var blockchain []*block

// NewBlock creates a new block, calculates its hash and appends it to the blockchain.
// transaction: any transaction string (e.g., "bob to alice123")
// nonce: any integer value
// previousHash: hash of the previous block in the chain
func NewBlock(transaction string, nonce int, previousHash string) *block {
	newIndex := len(blockchain)
	b := &block{
		Index:        newIndex,
		Timestamp:    time.Now(),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
	}

	// Create and set the hash of the new block.
	b.Hash = b.CreateHash()

	// Append the block to the global blockchain.
	blockchain = append(blockchain, b)

	return b
}

// CreateHash builds the string from block fields and uses SHA-256 to compute the hash.
// Required concatenation:
// transaction + nonce + previousHash + index + timestamp
func (b *block) CreateHash() string {
	stringToHash := fmt.Sprintf("%s%d%s%d%s",
		b.Transaction,
		b.Nonce,
		b.PreviousHash,
		b.Index,
		b.Timestamp.Format(time.RFC3339Nano),
	)
	return CalculateHash(stringToHash)
}

// ListBlocks prints all the blocks in a nice format.
func ListBlocks() {
	fmt.Println("========== BLOCKCHAIN ==========")
	for _, b := range blockchain {
		fmt.Println("--------------------------------")
		fmt.Printf("Index       : %d\n", b.Index)
		fmt.Printf("Timestamp   : %s\n", b.Timestamp.Format(time.RFC3339Nano))
		fmt.Printf("Transaction : %s\n", b.Transaction)
		fmt.Printf("Nonce       : %d\n", b.Nonce)
		fmt.Printf("Prev Hash   : %s\n", b.PreviousHash)
		fmt.Printf("Hash        : %s\n", b.Hash)
	}
	fmt.Println("================================")
}

// ChangeBlock changes the transaction of a given block reference.
// This simulates tampering with the blockchain.
func ChangeBlock(b *block, newTransaction string) {
	if b == nil {
		return
	}
	b.Transaction = newTransaction
	// IMPORTANT: we DO NOT automatically recompute hashes of this block
	// or subsequent blocks – this makes tampering detectable by VerifyChain().
}

// VerifyChain verifies the integrity of the entire blockchain.
// It checks:
// 1. The stored Hash of each block matches a freshly calculated hash.
// 2. Each block's PreviousHash matches the Hash of the previous block.
// It prints whether the chain is valid or which block failed verification.
func VerifyChain() bool {
	if len(blockchain) == 0 {
		fmt.Println("Blockchain is empty.")
		return false
	}

	for i, b := range blockchain {
		// Recalculate hash for current block and compare
		expectedHash := b.CreateHash()
		if b.Hash != expectedHash {
			fmt.Printf("Blockchain verification FAILED at block %d: stored hash does not match calculated hash.\n", i)
			return false
		}

		// For all blocks except genesis, check PreviousHash linkage
		if i > 0 {
			prevBlock := blockchain[i-1]
			if b.PreviousHash != prevBlock.Hash {
				fmt.Printf("Blockchain verification FAILED between blocks %d and %d: previous hash mismatch.\n", i-1, i)
				return false
			}
		}
	}

	fmt.Println("Blockchain verification SUCCESS: all blocks are valid.")
	return true
}

// CalculateHash calculates SHA-256 hash of the given string and returns it as hex string.
// Required by assignment.
func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

// GetBlockchain exposes the underlying blockchain slice for read-only purposes.
// (Used by main.go only for demonstration if needed.)
func GetBlockchain() []*block {
	return blockchain
}

