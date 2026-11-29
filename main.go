package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const SIZE = 10_000_000 // размер слайса с данными
const CHUNKS = 8        // количество частей для параллельного поиска

// generateRandomElements генерирует слайс из size случайных положительных чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	slice := make([]int, size)
	for i := range slice {
		slice[i] = rand.Intn(1_000_000) + 1
	}

	return slice
}

// maximum находит максимальное значение в слайсе целых чисел.
func maximum(slice []int) int {
	if len(slice) == 0 {
		return 0
	}

	maxValue := slice[0]
	for _, value := range slice[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks находит максимальное значение слайса, разделив его на CHUNKS частей
// и обрабатывая каждую часть в отдельной горутине.
func maxChunks(slice []int) int {
	if len(slice) == 0 {
		return 0
	}

	chunkSize := len(slice) / CHUNKS
	partMax := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		startIndex := i * chunkSize
		endIndex := startIndex + chunkSize
		if i == CHUNKS-1 {
			endIndex = len(slice) // последний кусок забирает остаток
		}

		wg.Add(1)
		go func(part []int, index int) {
			defer wg.Done()
			partMax[index] = maximum(part)
		}(slice[startIndex:endIndex], i)
	}
	wg.Wait()

	return maximum(partMax)
}

func main() {
	fmt.Printf("Генерация %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)

	start := time.Now()
	maxSingle := maximum(data)
	singleDuration := time.Since(start)

	start = time.Now()
	maxMulti := maxChunks(data)
	multiDuration := time.Since(start)

	fmt.Printf("Однопоточный поиск: максимум %d, время %d мкс\n",
		maxSingle, singleDuration.Microseconds())
	fmt.Printf("Многопоточный поиск: максимум %d, время %d мкс\n",
		maxMulti, multiDuration.Microseconds())
}
