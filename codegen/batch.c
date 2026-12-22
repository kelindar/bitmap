// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

#include <stdint.h>

// gocc: _and_four(a []uint64, b []*uint64)
// gocc-omit-cap: a, b
void _and_four(uint64_t* restrict a, uint64_t a_len, uint64_t** b, uint64_t b_len) {
    for (uint64_t i = 0; i < a_len; ++i) {
        a[i] &= b[0][i] & b[1][i] & b[2][i] & b[3][i];
    }
}

// gocc: _andn_four(a []uint64, b []*uint64)
// gocc-omit-cap: a, b
void _andn_four(uint64_t* restrict a, uint64_t a_len, uint64_t** b, uint64_t b_len) {
    for (uint64_t i = 0; i < a_len; ++i) {
        a[i] &= ~(b[0][i] | b[1][i] | b[2][i] | b[3][i]);
    }
}

// gocc: _or_four(a []uint64, b []*uint64)
// gocc-omit-cap: a, b
void _or_four(uint64_t* restrict a, uint64_t a_len, uint64_t** b, uint64_t b_len) {
    for (uint64_t i = 0; i < a_len; ++i) {
        a[i] |= b[0][i] | b[1][i] | b[2][i] | b[3][i];
    }
}

// gocc: _xor_four(a []uint64, b []*uint64)
// gocc-omit-cap: a, b
void _xor_four(uint64_t* restrict a, uint64_t a_len, uint64_t** b, uint64_t b_len) {
    for (uint64_t i = 0; i < a_len; ++i) {
        a[i] ^= b[0][i] ^ b[1][i] ^ b[2][i] ^ b[3][i];
    }
}
