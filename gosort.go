// Alan Makhmudov 251ADB106
// Resources used: A Tour of Go (go.dev/tour); course lectures "12-go Introduction to Go" and "13-go Go basics" (DE0917); assignment text (WaitGroup and strconv hints); AI: Claude (Anthropic) via Claude Code CLI, no shareable link; prompt quoted in comments

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Alan"
	StudentSurname = "Makhmudov"
	StudentID      = "251ADB106"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (Claude): prompt "do the Go graded lab, use the materials of the course".
//   Claude wrote the functions below; I checked them with go test -race.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// Smallest c with c*c >= n is ceil(sqrt(n)). Integers only, so there are
	// no rounding errors from math.Sqrt.
	c := 0
	for c*c < n {
		c++
	}
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k  // every chunk gets at least this many
	extra := len(nums) % k // the first `extra` chunks get one more
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end] // sub-slice: shares memory with nums
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// One slice is finished; the rest of the other one is already sorted.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	var result []int
	for _, c := range chunks {
		result = MergeTwo(result, c)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1) // one more goroutine to wait for (before starting it)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk) // each goroutine sorts only its own chunk: no data race
		}(c)
	}
	wg.Wait() // blocks until every goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Chunks are sub-slices, so sorting them would sort nums too: work on a copy.
	work := make([]int, len(nums))
	copy(work, nums)

	chunks := SplitChunks(work, ChunkCount(len(work)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
