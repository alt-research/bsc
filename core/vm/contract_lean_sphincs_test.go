// Copyright 2026 The go-ethereum Authors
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

package vm

import (
	"bytes"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"gopkg.in/yaml.v3"
)

func leanSphincsEVM(t *testing.T, db StateDB, cfg *params.ChainConfig, ts uint64) *EVM {
	t.Helper()
	return NewEVM(BlockContext{BlockNumber: big.NewInt(60_000_000), Time: ts,
		Difficulty: big.NewInt(2), GasLimit: 30_000_000}, db, cfg, Config{})
}

func TestLeanSphincsGethVectors(t *testing.T) {
	files, err := filepath.Glob("../../crypto/leansphincs/testdata/ethlib/verify/*/data.yaml")
	if err != nil || len(files) != 26 {
		t.Fatalf("Geth verification corpus: got %d files, error %v", len(files), err)
	}
	cfg := *params.ChapelChainConfig
	activation := uint64(0)
	cfg.AltLayerLeanSphincsTime = &activation
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	evm := leanSphincsEVM(t, db, &cfg, 1_800_000_000)
	for _, file := range files {
		t.Run(filepath.Base(filepath.Dir(file)), func(t *testing.T) {
			var vector struct {
				Input struct {
					PublicKey          string `yaml:"public_key"`
					Message, Signature string
				}
				Output *bool
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if err := yaml.Unmarshal(data, &vector); err != nil {
				t.Fatal(err)
			}
			input := bytes.Join([][]byte{hexutil.MustDecode(vector.Input.PublicKey), hexutil.MustDecode(vector.Input.Message), hexutil.MustDecode(vector.Input.Signature)}, nil)
			want := make([]byte, 32)
			if vector.Output != nil && *vector.Output {
				want[31] = 1
			}
			out, left, err := evm.StaticCall(common.Address{}, leanSphincsAddress, input, NewGasBudget(leanSphincsGas))
			if err != nil || left.RegularGas != 0 || !bytes.Equal(out, want) {
				t.Fatalf("STATICCALL returned %x, gas left %d, err %v; want %x", out, left.RegularGas, err, want)
			}
		})
	}
	_, _, err = evm.StaticCall(common.Address{}, leanSphincsAddress, nil, NewGasBudget(leanSphincsGas-1))
	if err != ErrOutOfGas {
		t.Fatalf("want ErrOutOfGas before validating length, got %v", err)
	}
}

func TestLeanSphincsActivation(t *testing.T) {
	cfg := *params.ChapelChainConfig
	ts := uint64(1_800_000_000)
	cfg.AltLayerLeanSphincsTime = &ts
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	// Before activation the address may already contain ordinary contract code.
	db.SetCode(leanSphincsAddress, common.FromHex("0x602a60005360016000f3"), tracing.CodeChangeUnspecified)
	for _, c := range []struct {
		at     uint64
		active bool
	}{{ts - 1, false}, {ts, true}, {ts + 1, true}, {ts - 1, false}} {
		evm := leanSphincsEVM(t, db, &cfg, c.at)
		rules := cfg.Rules(evm.Context.BlockNumber, false, c.at)
		_, present := ActivePrecompiledContracts(rules)[leanSphincsAddress]
		addresses := ActivePrecompiles(rules)
		if present != c.active || slices.Contains(addresses, leanSphincsAddress) != c.active {
			t.Fatalf("execution, RPC or warm registry differs at %d", c.at)
		}
		db.Prepare(rules, common.Address{}, common.Address{}, nil, addresses, nil)
		if db.AddressInAccessList(leanSphincsAddress) != c.active {
			t.Fatalf("wrong warm address at %d", c.at)
		}
		out, _, err := evm.StaticCall(common.Address{}, leanSphincsAddress, nil, NewGasBudget(leanSphincsGas))
		want := []byte{42}
		if c.active {
			want = make([]byte, 32)
		}
		if err != nil || !bytes.Equal(out, want) {
			t.Fatalf("at %d got %x, %v", c.at, out, err)
		}
	}
	rules := cfg.Rules(big.NewInt(60_000_000), false, ts)
	delete(ActivePrecompiledContracts(rules), leanSphincsAddress)
	if _, ok := ActivePrecompiledContracts(rules)[leanSphincsAddress]; !ok {
		t.Fatal("RPC override mutated the shared registry")
	}
	cfg.Parlia = nil
	if _, ok := ActivePrecompiledContracts(cfg.Rules(big.NewInt(60_000_000), false, ts))[leanSphincsAddress]; ok {
		t.Fatal("non-Parlia chain unexpectedly opted in")
	}
	for _, network := range []*params.ChainConfig{params.BSCChainConfig, params.ChapelChainConfig} {
		if network.AltLayerLeanSphincsTime != nil {
			t.Fatal("enabled by public chain config")
		}
	}
}
