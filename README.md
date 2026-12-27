<p align="center">
<img width="300" height="100" src=".github/logo.png" border="0" alt="kelindar/bitmap">
<br>
<img src="https://img.shields.io/github/go-mod/go-version/kelindar/bitmap" alt="Go Version">
<a href="https://pkg.go.dev/github.com/kelindar/bitmap"><img src="https://pkg.go.dev/badge/github.com/kelindar/bitmap" alt="PkgGoDev"></a>
<a href="https://opensource.org/licenses/MIT"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License"></a>
<a href="https://coveralls.io/github/kelindar/bitmap"><img src="https://coveralls.io/repos/github/kelindar/bitmap/badge.svg" alt="Coverage"></a>
</p>

## SIMD-Vectorized Bitmap (Bitset) in Go

A `bitmap.Bitmap` is a slice of 64-bit words. Its zero value is ready to use. Each word holds 64 consecutive indexes, so storage depends on the largest index you set. This works well for dense sets such as row indexes in [kelindar/column](https://github.com/kelindar/column). For widely spaced indexes, consider a compressed representation such as [Roaring](https://github.com/RoaringBitmap/roaring).

## Features

- Combine bitmaps in place with `And`, `AndNot`, `Or`, and `Xor`.
- Count bits, find the first or last set or clear bit, and visit set bits in order.
- Filter indexes in place or compute the sum, minimum, and maximum of selected values.
- Reuse storage with `Clone` and `Clear`. Growing a bitmap beyond its capacity allocates new storage.
- Read and write binary records with `ReadFrom` and `WriteTo`. For zero-copy access to the underlying words, `ToBytes` and `FromBytes` share memory with their input and omit the record header.

The package selects accelerated operations at runtime on supported amd64 and ARM64 CPUs. Build with `-tags noasm` to use the Go implementations.

## Documentation

- [Boolean Algebra](#boolean-algebra)
- [Single Bit Operations](#single-bit-operations)
- [Bit Count and Search](#bit-count-and-search)
- [Iterate and Filter](#iterate-and-filter)
- [Example Usage](#example-usage)
- [Benchmarks](#benchmarks)
- [Contributing](#contributing)
- [License](#license)

```go
import "github.com/kelindar/bitmap"
```

## Boolean Algebra

Each column in the diagram represents a book. Each row is a bitmap for one property. A set bit means that the book has that property.

<p align="center">
<img width="630" height="175" src=".github/bitmap1.png" border="0" alt="Four property bitmaps for twelve books">
</p>

To find recent books available as e-books, intersect the two bitmaps. Boolean operations modify the receiver, so clone the first bitmap to keep the original index intact. The examples below number the columns from zero, left to right.

```go
recent := bitmap.Bitmap{0b1110_1011_0101}
ebooks := bitmap.Bitmap{0b1101_1101_0111}
books := recent.Clone(nil)
books.And(ebooks) // indexes 0, 2, 4, 7, 10, 11
```

<p align="center">
<img width="630" height="175" src=".github/bitmap2.png" border="0" alt="Six books match both the recent and e-book indexes">
</p>

To exclude bestsellers, clear their bits from the result.

```go
bestsellers := bitmap.Bitmap{0b1100_0100_0010}
books.AndNot(bestsellers) // indexes 0, 2, 4, 7
```

<p align="center">
<img width="630" height="175" src=".github/bitmap3.png" border="0" alt="Four recent e-books remain after excluding bestsellers">
</p>

## Single Bit Operations

Indexes start at zero. `Set` grows the bitmap as needed. Outside the current bitmap, `Contains` returns false and `Remove` does nothing.

```go
var books bitmap.Bitmap
books.Set(3)
println(books.Contains(3)) // true
books.Remove(3)
println(books.Contains(3)) // false
```

## Bit Count and Search

`Count` counts set bits. `CountTo(n)` counts set bits before index `n`, with `math.MaxUint32` reserved for the full count.

```go
books := bitmap.Bitmap{0b1011}
println(books.Count())    // 3
println(books.CountTo(3)) // 2
```

`Min` and `Max` find the first and last set bits. `MinZero` and `MaxZero` find the first and last clear bits. Each returns an index and a boolean indicating whether it found a match.

<p align="center">
<img width="630" height="125" src=".github/bitmap4.png" border="0" alt="First and last set and clear bits in a twelve-position illustration">
</p>

The diagram illustrates twelve positions. In Go, searches cover every bit in the bitmap's words. For example, `bitmap.Bitmap{1}.MaxZero()` returns `63, true`.

## Iterate and Filter

`Range` calls the callback once for each set bit in ascending index order. The callback has no return value. `Filter` clears each bit for which its predicate returns false and continues with the next set bit.

```go
books := bitmap.Bitmap{0b1101}
books.Range(func(i uint32) {
    println(i) // 0, 2, 3
})
books.Filter(func(i uint32) bool {
    return i%2 == 0
})
// Only indexes 0 and 2 remain.
```

## Example Usage

Use a bitmap to select rows from a slice. The package functions `Sum`, `Min`, and `Max` operate on the selected values. The methods `selected.Min()` and `selected.Max()` return indexes.

```go
package main

import (
    "fmt"

    "github.com/kelindar/bitmap"
)

func main() {
    prices := []int64{12, 30, 8, 25}
    var selected bitmap.Bitmap
    selected.Set(0)
    selected.Set(2)

    fmt.Println(bitmap.Sum(prices, selected)) // 20
    fmt.Println(bitmap.Min(prices, selected)) // 8 true
    fmt.Println(bitmap.Max(prices, selected)) // 12 true
}
```

With no selected values, `Sum` returns zero and both `Min` and `Max` return zero and false. Bits beyond the end of the slice are ignored.

## Benchmarks

Run the Go benchmarks from the repository root. `BenchmarkDensity` measures iteration, filtering, and aggregation on 16,384 positions at several densities and with alternating runs of full and empty words. `BenchmarkDense` compares reductions across numeric types on a full bitmap.

```sh
go test -run '^$' -bench '^(BenchmarkDensity|BenchmarkDense)$' -benchmem
```

The standalone [benchmark suite](bench) uses [kelindar/bench](https://github.com/kelindar/bench) against the local checkout. Run it from its own Go module.

```sh
cd bench
go run .                         # Compare with and update bench.gob
go run . -bench=and4 -n          # Run a prefix without updating the baseline
go run -tags noasm . -bench=and4 -n
```

Bitwise cases use roughly 4K, 100K and 10M bits. For example, `and4` combines four distinct inputs in one call and `and4/loop` uses four successive calls. Both reuse the destination in place. The suite also covers point operations, counting, sparse and dense scans, aggregates, storage and codecs. `copy-filter` includes restoring the input on every iteration.

## Contributing

Pull requests are welcome. [Roman Atachiants](https://www.linkedin.com/in/atachiants/) maintains this library.

## License

Bitmap is licensed under the [MIT License](LICENSE).
