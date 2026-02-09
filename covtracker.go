package main

import (
	"syscall"
	"unsafe"
)

const BitmapSize = 64 * 1024 // 64KB is the industry standard (AFL)

// TODO: Proper way of using shared memory in Go
func SetupSHM() (uintptr, []byte) {
	// 1. Create a Shared Memory segment (shmget)
	// IPC_PRIVATE ensures a new segment, 0666 are permissions
	shmid, _, err := syscall.Syscall(syscall.SYS_SHMGET, 0, BitmapSize, 0666|01000) // 01000 is IPC_CREAT
	if err != 0 {
		panic("Failed to create SHM")
	}

	// 2. Attach to the segment (shmat)
	addr, _, err := syscall.Syscall(syscall.SYS_SHMAT, shmid, 0, 0)
	if err != 0 {
		panic("Failed to attach SHM")
	}

	// 3. Convert the raw address into a Go-readable slice
	bitmap := (*[BitmapSize]byte)(unsafe.Pointer(addr))[:]

	CleanBitmap(bitmap)
	// Now 'bitmap' is a slice that updates in real-time when the target writes to it!
	return shmid, bitmap
}

func CleanBitmap(bitmap []byte) {
	for i := range bitmap {
		bitmap[i] = 0
	}
}

func CheckRunEdges(runBitmap []byte, trackerBitmap []byte) (bool, int) {
	discovered := false
	totalDiscovered := 0
	for i := 0; i < BitmapSize; i++ {
		if runBitmap[i] != 0 {
			totalDiscovered++
			if trackerBitmap[i] == 0 {
				trackerBitmap[i] = 1 // Mark as seen
				discovered = true
			}
		}
	}
	return discovered, totalDiscovered
}
