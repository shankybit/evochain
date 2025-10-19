package blockchain

import (
	"encoding/json"
	"time"
)

type Block struct {
	PrevHash     string   `json:"prevHash"`
	Timestamp    int64    `json:"timestamp"`
	Nonce        int      `json:"nonce"`
	Transactions []string `json:"transactions"`
}

func NewBlock(prevHash string, nonce int) *Block {
	block := new(Block)
	block.PrevHash = prevHash
	block.Timestamp = time.Now().UnixNano()
	block.Nonce = nonce
	block.Transactions = []string{}

	return block
}

func (b Block) ToJson() {
	// json.Marshal(Block)
}
