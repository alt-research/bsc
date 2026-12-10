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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto/leansphincsv2"
)

var leanSphincsV2Address = common.HexToAddress("0x010003")

const leanSphincsV2Gas = 24_000

type leanSphincsV2Verifier struct{}

func (leanSphincsV2Verifier) Name() string              { return "LEANSPHINCS_V2_VERIFY" }
func (leanSphincsV2Verifier) RequiredGas([]byte) uint64 { return leanSphincsV2Gas }
func (leanSphincsV2Verifier) Run(input []byte) ([]byte, error) {
	const messageEnd = leansphincsv2.PublicKeySize + leansphincsv2.MessageSize
	word := make([]byte, 32)
	if len(input) == messageEnd+leansphincsv2.SignatureSize &&
		leansphincsv2.Verify(input[:leansphincsv2.PublicKeySize], input[leansphincsv2.PublicKeySize:messageEnd], input[messageEnd:]) {
		word[31] = 1
	}
	return word, nil
}
