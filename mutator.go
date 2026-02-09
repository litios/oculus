package main

import "math/rand"

// Mutate flips a random bit in the provided byte slice
func RandomBitFlip(data []byte) []byte {
	if len(data) == 0 {
		return data
	}

	// Create a copy to avoid modifying the original seed
	mutated := make([]byte, len(data))
	copy(mutated, data)

	// Pick a random byte
	byteIdx := rand.Intn(len(mutated))

	// Pick a random bit (0-7)
	bitIdx := uint(rand.Intn(8))

	// Flip the bit using XOR and a bitmask
	mutated[byteIdx] ^= (1 << bitIdx)

	return mutated
}

func ByteSwap(data []byte) []byte {
	if len(data) < 2 {
		return data
	}

	// Create a copy to avoid modifying the original seed
	swapped := make([]byte, len(data))
	copy(swapped, data)

	// Pick two distinct random byte indices
	idx1 := rand.Intn(len(swapped))
	idx2 := rand.Intn(len(swapped))
	for idx1 == idx2 {
		idx2 = rand.Intn(len(swapped))
	}

	// Swap the bytes
	swapped[idx1], swapped[idx2] = swapped[idx2], swapped[idx1]

	return swapped
}

func MutateInput(input []byte) []byte {
	// Randomly choose a mutation strategy
	switch rand.Intn(2) {
	case 0:
		return RandomBitFlip(input)
	case 1:
		return ByteSwap(input)
	default:
		return input
	}
}
