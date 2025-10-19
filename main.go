package main

import (
	"log"

	"github.com/shankybit/evochain/blockchain"
	"github.com/shankybit/evochain/constants"
)

func init() {
	log.SetPrefix(constants.BLOCKCHAIN_NAME + ":")
}

func main() {
	block := blockchain.NewBlock("0x", 1)
	log.Println(block)
}
