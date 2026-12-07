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
	"github.com/ethereum/go-ethereum/crypto/leansphincs"
)

// This callable template allocation is enabled only by the chain's genesis configuration.
var leanSphincsAddress = common.HexToAddress("0x010001")

const leanSphincsGas = 13_200

type leanSphincsVerifier struct{}

func (leanSphincsVerifier) Name() string              { return "LEANSPHINCS_VERIFY" }
func (leanSphincsVerifier) RequiredGas([]byte) uint64 { return leanSphincsGas }
func (leanSphincsVerifier) Run(input []byte) ([]byte, error) {
	const messageEnd = leansphincs.PublicKeySize + leansphincs.MessageSize
	word := make([]byte, 32)
	if len(input) == messageEnd+leansphincs.SignatureSize &&
		leansphincs.Verify(input[:leansphincs.PublicKeySize], input[leansphincs.PublicKeySize:messageEnd], input[messageEnd:]) {
		word[31] = 1
	}
	return word, nil
}
