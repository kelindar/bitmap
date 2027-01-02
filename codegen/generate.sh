#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

# Set GOCC_SERVER to another endpoint, or to an empty string for local Clang.
if [[ -z ${GOCC_SERVER+x} ]]; then
    export GOCC_SERVER=https://gocc.onrender.com
    # Only send credentials to a server selected explicitly by the caller.
    unset GOCC_TOKEN
fi

GOCC="go run github.com/kelindar/gocc/cmd/gocc@v0.4.0"

$GOCC -o ../ --package bitmap simd.c --arch avx2   -O3 -s _avx2
$GOCC -o ../ --package bitmap reduce.c --arch avx2 -O3 --compiler-option=-fno-finite-math-only -s _avx2
$GOCC -o ../ --package bitmap masked.c --arch amd64 -O3 -mbmi -s _amd64
$GOCC -o ../ --package bitmap batch.c --arch avx2  -O3 -s _avx2

# -mavx512vpopcntdq is there for _count. The AVX-512 kernels are only used on
# processors that have that extension, see hasAvx512 in bitmap_amd64.go.
$GOCC -o ../ --package bitmap simd.c --arch avx512 -O3 -mavx512vpopcntdq -s _avx512 --function-suffix _avx512

$GOCC -o ../ --package bitmap simd.c --arch arm64  -O3 -s _arm64
$GOCC -o ../ --package bitmap reduce.c --arch arm64 -O3 -s _arm64
