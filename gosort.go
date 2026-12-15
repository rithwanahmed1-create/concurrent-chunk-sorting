// RithwanAhmed JabarullahKhan 241ADB143
// Resources used: Concurrent Chunk Sorting lab instructions; OpenAI ChatGPT (initial implementation in an earlier conversation; follow-up AI review: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "RithwanAhmed"
	StudentSurname = "JabarullahKhan"
	StudentID      = "241ADB143"
)

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted the integer square-root search.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	// Find the smallest integer k for which k*k >= n.
	// Using division instead of multiplication prevents integer overflow.
	low, high := 4, n
	for low < high {
		mid := low + (high-low)/2
		if mid > (n-1)/mid {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted the quotient and remainder approach.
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

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted the two-index merge.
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

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted the balanced recursive merge.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}

	mid := len(chunks) / 2
	left := MergeAll(chunks[:mid])
	right := MergeAll(chunks[mid:])
	return MergeTwo(left, right)
}

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI adapted the WaitGroup example from section 6.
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

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted the complete sorting pipeline and copy.
func ConcurrentSort(nums []int) []int {
	copied := append([]int(nil), nums...)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): prompt "Graded lab: Concurrent Chunk Sorting in Go" (full lab brief).
// Follow-up AI review link: https://chatgpt.com/share/6b21aa71-d648-83ed-826e-2f201d1abafc. AI drafted parsing using the lab's section 6 guidance.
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
