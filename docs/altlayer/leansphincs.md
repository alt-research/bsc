# leanSPHINCS verification on private BSC templates

On a Parlia chain, set `config.altLayerLeanSphincsTime` in the genesis document to a Unix timestamp in seconds. An omitted or null field leaves the existing fork's execution and warm-address sets unchanged; zero activates at genesis. Native execution and RPC use the block timestamp, including when replaying earlier blocks. Distribute the same chain configuration to every validator, full node and alternate client before activation. Future timestamps participate in the fork ID; the usual genesis-time fork ID exclusion applies. Use a dedicated genesis/chain ID for a new network and check whether the test address already holds code before activating on an existing chain.

| Property | Template v1 |
| --- | --- |
| Callable address | `0x0000000000000000000000000000000000010001` |
| Input | Raw concatenation of a 32-byte public key, 32-byte message digest and 7,740-byte leanSPHINCS signature |
| Result | 32-byte big-endian 1 for a valid signature, otherwise 32-byte zero (including invalid length) |
| Gas | 13,200 execution gas even for malformed input. Less returns out of gas. Calldata and call overhead are separate. |

The implementation imports the unchanged cryptographic package and official vectors from [go-ethereum PR #36137 at 937a8408](https://github.com/ethereum/go-ethereum/tree/937a84088dc0c7e6e630a47a65e1b0898107e25f/crypto/leansphincs). Ethereum's proposed EIP-8141 protocol verifier and BNB's BEP-736 standard-signature verifiers are separate interfaces. This template uses the same experimental address and wire format as the AltLayer OP and Orbit templates.

A smart account should bind chain ID, account, nonce, operation and verifier version in the digest and require success with a full 32-byte return word equal to one. This feature adds contract verification only; existing EOA authorization and the Parlia header/vote rules continue to apply.

Run `go test ./crypto/leansphincs ./core ./core/vm ./params ./core/forkid -run 'TestVectors|LeanSphincs'` for the cryptography, EVM, activation and compatibility checks. The core package also replays the same two signed guard transactions as reth-bsc and checks their gas, return data, storage, state roots and receipt roots.


## leanSPHINCS with 18-byte hashes

Set `config.altLayerLeanSphincsV2Time` in a custom Parlia genesis. Align the schedule on all nodes before the activation. Existing post-genesis history cannot be reconfigured retroactively.

The new verifier uses address `0x0000000000000000000000000000000000010003`.
Input is exactly `public_key[36] || message[36] || signature[5646]`.
A successful verification returns an ABI word of one. Invalid inputs return zero.
The execution charge is 24,000 gas for this experimental template, including malformed inputs.
The schedule is disabled when unspecified. The original verifier at `0x010001` retains
its 32/32/7,740-byte interface and separate activation. Use a new key and signing
implementation for the 18-byte hash profile. The new encoding is incompatible with the old one.

The Go implementation follows [Geth #36137 at 69b0f1d1](https://github.com/ethereum/go-ethereum/tree/69b0f1d1b978c552c3a64a6609ad9ec75e36e00e/crypto/leansphincs).
The Rust verifier follows [the same upstream reference at 164608f](https://github.com/ethereum/lean-sphincs/blob/164608fbb6652e77625b1d024ab85a8c738d808e/evm/sphincs.py).
The gas and address are local template choices. Ethereum’s frame transaction ABI is separate.
