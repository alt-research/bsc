// Copyright 2017 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package core

import (
	"bytes"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/holiman/uint256"
)

// This same signed-transaction fixture is run by the reth-bsc template.
func TestLeanSphincsSignedTransactionParity(t *testing.T) {
	var f struct {
		Config                  params.ChainConfig
		Sender, Guard, Coinbase common.Address
		SenderBalance           string        `json:"sender_balance"`
		GuardNonce              uint64        `json:"guard_nonce"`
		GuardCode               hexutil.Bytes `json:"guard_code"`
		PreStateRoot            common.Hash   `json:"pre_state_root"`
		Blocks                  []struct {
			Height, Timestamp, Gas uint64
			GasLimit               uint64        `json:"gas_limit"`
			Raw                    hexutil.Bytes `json:"raw_transaction"`
			Transaction, Storage   common.Hash
			Return                 hexutil.Bytes
			StateRoot              common.Hash `json:"state_root"`
			ReceiptRoot            common.Hash `json:"receipts_root"`
		}
	}
	raw, err := os.ReadFile("testdata/lean-sphincs-signed-blocks.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Blocks) != 2 {
		t.Fatalf("unexpected number of fixture blocks: %d", len(f.Blocks))
	}
	backing := state.NewDatabaseForTesting()
	defer backing.TrieDB().Close()
	db, err := state.New(types.EmptyRootHash, backing)
	if err != nil {
		t.Fatal(err)
	}
	balance, err := uint256.FromDecimal(f.SenderBalance)
	if err != nil {
		t.Fatal(err)
	}
	db.SetBalance(f.Sender, balance, tracing.BalanceChangeUnspecified)
	db.SetNonce(f.Guard, f.GuardNonce, tracing.NonceChangeUnspecified)
	db.SetCode(f.Guard, f.GuardCode, tracing.CodeChangeUnspecified)
	root, err := db.Commit(0, true, false)
	if err != nil || root != f.PreStateRoot {
		t.Fatalf("prestate root: %s, %v", root, err)
	}
	if err := backing.TrieDB().Commit(root, false); err != nil {
		t.Fatal(err)
	}
	for _, b := range f.Blocks {
		db, err = state.New(root, backing)
		if err != nil {
			t.Fatal(err)
		}
		var tx types.Transaction
		if err := tx.UnmarshalBinary(b.Raw); err != nil {
			t.Fatal(err)
		}
		if tx.Hash() != b.Transaction {
			t.Fatalf("block %d: transaction hash %s", b.Height, tx.Hash())
		}
		number := new(big.Int).SetUint64(b.Height)
		signer := types.MakeSigner(&f.Config, number, b.Timestamp)
		msg, err := TransactionToMessage(&tx, signer, nil)
		if err != nil || msg.From != f.Sender {
			t.Fatalf("block %d: sender recovery failed: %v", b.Height, err)
		}
		block := vm.BlockContext{CanTransfer: CanTransfer, Transfer: Transfer, BlockNumber: number,
			Time: b.Timestamp, Difficulty: big.NewInt(2), GasLimit: b.GasLimit, Coinbase: f.Coinbase, BaseFee: new(big.Int)}
		evm := vm.NewEVM(block, db, &f.Config, vm.Config{})
		db.SetTxContext(tx.Hash(), 0)
		result, err := ApplyMessage(evm, msg, NewGasPool(b.GasLimit))
		if err != nil {
			t.Fatal(err)
		}
		if result.Err != nil || !bytes.Equal(result.ReturnData, b.Return) || result.UsedGas != b.Gas {
			t.Fatalf("block %d: return %x, gas %d, error %v", b.Height, result.ReturnData, result.UsedGas, result.Err)
		}
		if got := db.GetState(f.Guard, common.Hash{}); got != b.Storage {
			t.Fatalf("block %d: guard slot %s", b.Height, got)
		}
		receipt := MakeReceipt(evm, result, db, number, common.Hash{}, b.Timestamp, &tx, result.UsedGas, nil)
		if got := types.DeriveSha(types.Receipts{receipt}, trie.NewStackTrie(nil)); got != b.ReceiptRoot {
			t.Fatalf("block %d: receipts root %s", b.Height, got)
		}
		root, err = db.Commit(b.Height, true, false)
		if err != nil || root != b.StateRoot {
			t.Fatalf("block %d: state root %s, %v", b.Height, root, err)
		}
		if err := backing.TrieDB().Commit(root, false); err != nil {
			t.Fatal(err)
		}
	}
}
