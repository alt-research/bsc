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

package params

import (
	"encoding/json"
	"math/big"
	"testing"
)

func TestAltLayerLeanSphincsSchedule(t *testing.T) {
	for _, c := range []struct {
		config string
		at     uint64
		want   bool
	}{
		{`{"parlia":{}}`, 123, false},
		{`{"parlia":{},"altLayerLeanSphincsTime":null}`, 123, false},
		{`{"parlia":{},"altLayerLeanSphincsTime":0}`, 0, true},
		{`{"parlia":{},"altLayerLeanSphincsTime":100}`, 99, false},
		{`{"parlia":{},"altLayerLeanSphincsTime":100}`, 100, true},
		{`{"altLayerLeanSphincsTime":0}`, 123, false},
	} {
		var cfg ChainConfig
		if err := json.Unmarshal([]byte(c.config), &cfg); err != nil {
			t.Fatal(err)
		}
		if got := cfg.Rules(big.NewInt(0), false, c.at).IsAltLayerLeanSphincs; got != c.want {
			t.Fatalf("%s at %d: got %t", c.config, c.at, got)
		}
	}
	first, later := uint64(100), uint64(200)
	a, b := *ChapelChainConfig, *ChapelChainConfig
	a.AltLayerLeanSphincsTime, b.AltLayerLeanSphincsTime = &first, &later
	if err := a.CheckCompatible(&b, 1, 99); err != nil {
		t.Fatalf("future change: %v", err)
	}
	err := a.CheckCompatible(&b, 1, 150)
	if err == nil || err.RewindToTime != first-1 {
		t.Fatalf("changed an active fork: %v", err)
	}
}
