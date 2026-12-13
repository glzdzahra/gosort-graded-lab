// Zahra Guluzade 251ADC008
// Resources used: ChatGPT (AI assistance): https://chatgpt.com/share/6b1ecb9c-033c-83ed-8bfb-4b8795538dad

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Zahra"
	StudentSurname = "Guluzade"
	StudentID      = "251ADC008"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (ChatGPT): prompt: "Explain how to calculate ceil(sqrt(n)) safely in Go,
// with a minimum of four chunks, including the zero case."
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	root := int(math.Sqrt(float64(n)))
	if root < 1 {
		root = 1
	}

	// Correct any rounding from converting the floating-point square root.
	for root > n/root {
		root--
	}
	for root+1 <= n/(root+1) {
		root++
	}

	if root*root < n {
		root++
	}
	if root < 4 {
		return 4
	}
	return root
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (ChatGPT): prompt: "Show how to split a Go slice into exactly k balanced
// chunks, with larger chunks first, without changing the original slice."
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (ChatGPT): prompt: "Explain the two-pointer merge algorithm for two
// already-sorted integer slices, preserving duplicates and inputs."
func MergeTwo(a, b []int) []int {
	if len(a)+len(b) == 0 {
		return nil
	}

	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (ChatGPT): prompt: "How can I merge a slice of sorted slices by reusing
// a two-slice merge function, including empty input chunks?"
func MergeAll(chunks [][]int) []int {
	var merged []int
	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}
	return merged
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (ChatGPT): prompt: "Show how to start one goroutine per slice and wait
// for every goroutine using sync.WaitGroup."
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for _, chunk := range chunks {
		go func(current []int) {
			defer wg.Done()
			sortFn(current)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (ChatGPT): prompt: "Help connect the chunk-count, split, concurrent-sort,
// and merge functions while keeping the caller's input slice unchanged."
func ConcurrentSort(nums []int) []int {
	copied := append([]int(nil), nums...)
	chunkCount := ChunkCount(len(copied))
	chunks := SplitChunks(copied, chunkCount)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (ChatGPT): prompt: "Explain how to parse newline-separated integers in Go,
// trim whitespace, skip blank lines, and report the original line number on error."
func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	for lineIndex, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		number, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", lineIndex+1, trimmed)
		}
		numbers = append(numbers, number)
	}

	return numbers, nil
}
