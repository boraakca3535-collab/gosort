// Bora Akca 241ADB117
// Resources used: Tour of Go (go.dev/tour), Claude AI (link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Bora"
	StudentSurname = "Akca"
	StudentID      = "241ADB117"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude): prompt "help me do this lab step by step", link on line 2
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Claude): prompt "help me do this lab step by step", link on line 2
func SplitChunks(nums []int, k int) [][]int {
	chunks := [][]int{}
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunk := []int{}
		chunk = append(chunk, nums[start:end]...)
		chunks = append(chunks, chunk)
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (Claude): prompt "help me do this lab step by step" Link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae
//
//	I used the code from Claude for this function.
func MergeTwo(a, b []int) []int {
	result := []int{}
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
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Claude): prompt "help me do this lab step by step" Link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae
//
//	I used the code from Claude for this function.
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude): prompt "help me do this lab step by step" Link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae
//
//	I used the code from Claude for this function.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (Claude): prompt "help me do this lab step by step" Link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae
//
//	I used the code from Claude for this function.
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude): prompt "help me do this lab step by step" Link: https://claude.ai/share/38da4192-2e56-4aca-a8ed-49ef2bc5cfae
//
//	I used the code from Claude for this function.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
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
