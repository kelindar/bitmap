// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

#include <stdint.h>

// The source is nonempty. Match the operation codes in reduce.go.
// Use unsigned accumulators for signed sums so overflow wraps as in Go.
#define REDUCE(T, S) \
    if (op == 0) { \
        S sum = 0; \
        for (uint64_t i = 0; i < n; i++) sum += src[i]; \
        return sum; \
    } \
    T best = src[0]; \
    if (op == 1) { \
        for (uint64_t i = 0; i < n; i++) if (src[i] < best) best = src[i]; \
    } else { \
        for (uint64_t i = 0; i < n; i++) if (src[i] > best) best = src[i]; \
    } \
    return best

// gocc: _reducei8(src []int8, op int) int8
// gocc-omit-cap: src
int8_t _reducei8(int8_t *src, uint64_t n, int64_t op) {
    REDUCE(int8_t, uint8_t);
}

// gocc: _reduceu8(src []uint8, op int) uint8
// gocc-omit-cap: src
uint8_t _reduceu8(uint8_t *src, uint64_t n, int64_t op) {
    REDUCE(uint8_t, uint8_t);
}

// gocc: _reducei16(src []int16, op int) int16
// gocc-omit-cap: src
int16_t _reducei16(int16_t *src, uint64_t n, int64_t op) {
    REDUCE(int16_t, uint16_t);
}

// gocc: _reduceu16(src []uint16, op int) uint16
// gocc-omit-cap: src
uint16_t _reduceu16(uint16_t *src, uint64_t n, int64_t op) {
    REDUCE(uint16_t, uint16_t);
}

// gocc: _reducei32(src []int32, op int) int32
// gocc-omit-cap: src
int32_t _reducei32(int32_t *src, uint64_t n, int64_t op) {
    REDUCE(int32_t, uint32_t);
}

// gocc: _reduceu32(src []uint32, op int) uint32
// gocc-omit-cap: src
uint32_t _reduceu32(uint32_t *src, uint64_t n, int64_t op) {
    REDUCE(uint32_t, uint32_t);
}

// gocc: _reducei64(src []int64, op int) int64
// gocc-omit-cap: src
int64_t _reducei64(int64_t *src, uint64_t n, int64_t op) {
    REDUCE(int64_t, uint64_t);
}

// gocc: _reduceu64(src []uint64, op int) uint64
// gocc-omit-cap: src
uint64_t _reduceu64(uint64_t *src, uint64_t n, int64_t op) {
    REDUCE(uint64_t, uint64_t);
}

#ifdef __AVX2__
// Keep the original AVX2 addition order. Clang otherwise combines the four
// accumulators in pairs, which changes the rounding of floating-point sums.
#define FLOAT_SUM(T, lanes) \
    if (op == 0) { \
        _Pragma("clang fp reassociate(off)") \
        typedef T vec __attribute__((vector_size(32), aligned(1), may_alias)); \
        vec a = {}, b = {}, c = {}, d = {}; \
        uint64_t i = 0; \
        for (; i + 4 * lanes <= n; i += 4 * lanes) { \
            const vec *v = (const vec *)(src + i); \
            a += v[0]; b += v[1]; c += v[2]; d += v[3]; \
        } \
        a = d + (c + (b + a)); \
        for (int step = lanes / 2; step; step /= 2) \
            for (int j = 0; j < step; j++) a[j] += a[j + step]; \
        T sum = a[0]; \
        for (; i < n; i++) sum += src[i]; \
        return sum; \
    }

// VMINPS and VMAXPS return their second operand when either one is NaN. Keep the
// running result second, so a NaN never replaces it. Fast math is free to swap
// the operands and to drop the NaN checks, so this needs -fno-finite-math-only.
#define FLOAT_BEST(T, lanes, OP, VEC, START) \
    { \
        typedef T vec __attribute__((vector_size(32), aligned(1), may_alias)); \
        typedef int64_t wide __attribute__((vector_size(32))); \
        T best = START; \
        vec a = best - (vec){}, b = a, c = a, d = a; \
        uint64_t i = 0; \
        for (; i + 4 * lanes <= n; i += 4 * lanes) { \
            const vec *v = (const vec *)(src + i); \
            a = VEC(v[0], a); b = VEC(v[1], b); c = VEC(v[2], c); d = VEC(v[3], d); \
        } \
        a = VEC(VEC(a, b), VEC(c, d)); \
        a = VEC(a, (vec)__builtin_shufflevector((wide)a, (wide)a, 2, 3, 0, 1)); \
        a = VEC(a, (vec)__builtin_shufflevector((wide)a, (wide)a, 1, 0, 3, 2)); \
        for (int j = 0; j < lanes / 4; j++) if (a[j] OP best) best = a[j]; \
        for (; i < n; i++) if (src[i] OP best) best = src[i]; \
        if (best == START && src[0] != src[0]) { /* maybe nothing but NaN */ \
            int number = 0; \
            for (i = 0; i < n; i++) number |= src[i] == src[i]; \
            if (!number) best = src[0]; \
        } \
        return best; \
    }
#define FLOAT_MINMAX(T, lanes, MIN, MAX) \
    if (op == 1) FLOAT_BEST(T, lanes, <, MIN, __builtin_inf()) \
    FLOAT_BEST(T, lanes, >, MAX, -__builtin_inf())
#else
#define FLOAT_SUM(T, lanes)
#define FLOAT_MINMAX(T, lanes, MIN, MAX) REDUCE(T, T)
#endif

// gocc: _reducef32(src []float32, op int) float32
// gocc-omit-cap: src
float _reducef32(float *src, uint64_t n, int64_t op) {
    FLOAT_SUM(float, 8)
    FLOAT_MINMAX(float, 8, __builtin_ia32_minps256, __builtin_ia32_maxps256);
}

// gocc: _reducef64(src []float64, op int) float64
// gocc-omit-cap: src
double _reducef64(double *src, uint64_t n, int64_t op) {
    FLOAT_SUM(double, 4)
    FLOAT_MINMAX(double, 4, __builtin_ia32_minpd256, __builtin_ia32_maxpd256);
}
