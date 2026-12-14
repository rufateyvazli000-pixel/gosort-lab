// Rufat Eyvazli 251ADB127
// Resources used: A Tour of Go (https://go.dev/tour/),
// Go standard library documentation (https://pkg.go.dev/),
// ChatGPT (https://chatgpt.com/share/6b1efc96-691c-83eb-b37e-764447809eb5).>

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Rufat"
	StudentSurname = "Eyvazli"
	StudentID      = "251ADB127"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.
//I used chatgpt to understand how sync.WaitGroup coordinates gorourines

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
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
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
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
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result

}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
	for i := 0; i < len(current); i += 2 {
		if i+1 < len(current) {
	next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
		next = append(next, current[i])
			}
		}
		 current = next
	}
return MergeTwo(current[0], nil)

}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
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
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)

	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)

}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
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
