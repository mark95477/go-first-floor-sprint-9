package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	s := make([]int, 0, size)
	for range size {
		s = append(s, rand.Int())
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	return slices.Max(data)
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}
	var wg sync.WaitGroup
	s := make([]int, CHUNKS)
	v := len(data) / CHUNKS
	for i := range CHUNKS {
		start := i * v
		end := i*v + v
		if i == CHUNKS-1 {
			end = len(data)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s[i] = maximum(data[start:end])
		}()
	}
	wg.Wait()
	return maximum(s)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	max := maximum(data)
	elapsed := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mks\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mks\n", max, elapsed)
}
