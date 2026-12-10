package vm

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
)

func TestLeanSphincsV2EVM(t *testing.T) {
	raw, err := os.ReadFile("../../crypto/leansphincsv2/testdata/python_known_answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var kat struct{ PK, Msg, Sig string }
	if err := json.Unmarshal(raw, &kat); err != nil {
		t.Fatal(err)
	}
	wire, err := hex.DecodeString(kat.PK + kat.Msg + kat.Sig)
	if err != nil {
		t.Fatal(err)
	}
	cfg := *params.ChapelChainConfig
	timestamp := uint64(1_800_000_000)
	cfg.AltLayerLeanSphincsV2Time = &timestamp
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	for _, now := range []uint64{timestamp - 1, timestamp, timestamp + 1, timestamp - 1} {
		evm := leanSphincsEVM(t, db, &cfg, now)
		got, _, err := evm.StaticCall(common.Address{}, leanSphincsV2Address, wire, NewGasBudget(leanSphincsV2Gas))
		want := []byte(nil)
		if now >= timestamp {
			want = common.LeftPadBytes([]byte{1}, 32)
		}
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("timestamp %d: returned %x with %v", now, got, err)
		}
		if now >= timestamp {
			_, _, err := evm.StaticCall(common.Address{}, leanSphincsV2Address, wire, NewGasBudget(leanSphincsV2Gas-1))
			if err != ErrOutOfGas {
				t.Fatalf("wanted out of gas, got %v", err)
			}
		}
	}
}
