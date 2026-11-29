
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 10_000_000
	CHUNKS = 8
)

// generateRandomElements generates a slice of random positive integers.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(100_000) + 1
	}

	return data
}

// maximum returns the maximum value in a slice.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks finds the maximum value using concurrent processing.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	maxValues := make([]int, CHUNKS)

	var waitGroup sync.WaitGroup
	waitGroup.Add(CHUNKS)

	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(index int, chunk []int) {
			defer waitGroup.Done()
			maxValues[index] = maximum(chunk)
		}(i, data[start:end])
	}

	waitGroup.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maximumValue := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d мкс\n",
		maximumValue,
		elapsed,
	)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maximumValue = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d мкс\n",
		maximumValue,
		elapsed,
	)
}
