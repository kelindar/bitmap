// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

#include <stdint.h>

// Each input spans 64 values. The caller skips empty words and batches full ones.
// Use unsigned addition so signed overflow wraps as it does in Go.

// gocc: _sum64(src []int64, mask uint64) int64
// gocc-omit-cap: src
int64_t _sum64(int64_t *src, uint64_t n, uint64_t mask) {
    uint64_t sum = 0;
    do {
        sum += src[__builtin_ctzll(mask)];
        mask &= mask - 1;
    } while (mask);
    return sum;
}

// gocc: _min64(src []int64, mask uint64) int64
// gocc-omit-cap: src
int64_t _min64(int64_t *src, uint64_t n, uint64_t mask) {
    int64_t min = src[__builtin_ctzll(mask)];
    for (mask &= mask - 1; mask; mask &= mask - 1) {
        int64_t v = src[__builtin_ctzll(mask)];
        min = v < min ? v : min;
    }
    return min;
}

// gocc: _max64(src []int64, mask uint64) int64
// gocc-omit-cap: src
int64_t _max64(int64_t *src, uint64_t n, uint64_t mask) {
    int64_t max = src[__builtin_ctzll(mask)];
    for (mask &= mask - 1; mask; mask &= mask - 1) {
        int64_t v = src[__builtin_ctzll(mask)];
        max = v > max ? v : max;
    }
    return max;
}
