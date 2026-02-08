#include <sys/shm.h>
#include <stdint.h>
#include <stdlib.h>
#include <stdio.h>

uint8_t *fuzz_bitmap;
uint32_t prev_location = 0;

// This runs once at target startup
void __sanitizer_cov_trace_pc_guard_init(uint32_t *start, uint32_t *stop) {
    if (start == stop || *start) return;
    
    // Get the SHM ID from an environment variable set by Go
    char* shm_str = getenv("OCULUS_SHM_ID");
    if (!shm_str) return;

    int shmid = atoi(shm_str);
    fuzz_bitmap = shmat(shmid, 0x0, 0);
    
    for (uint32_t *x = start; x < stop; x++)
        *x = ++prev_location; // Assign unique IDs to guards
}

// This runs at EVERY edge/branch in the target code
void __sanitizer_cov_trace_pc_guard(uint32_t *guard) {
    if (!fuzz_bitmap) return;
    uint32_t cur_location = *guard;
    
    // The "Magic" XOR + Shift logic
    fuzz_bitmap[(cur_location ^ prev_location) % 65536]++;
    prev_location = cur_location >> 1;
}