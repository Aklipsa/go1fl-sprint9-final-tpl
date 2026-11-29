package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE           = 10_000_000 // размер слайса с данными
	CHUNKS         = 8          // количество частей для параллельного поиска
	maxRandomValue = 1_000_000  // верхняя граница случайных чисел (не включительно)
)

// generateRandomElements генерирует слайс из size случайных положительных чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	slice := make([]int, size)
	for i := range slice {
		slice[i] = rand.Intn(maxRandomValue) + 1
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

// chunkBounds вычисляет границы куска с номером chunkIndex при делении
// слайса длиной totalLength на CHUNKS частей. Последний кусок забирает остаток.
func chunkBounds(totalLength, chunkIndex int) (startIndex, endIndex int) {
	chunkSize := totalLength / CHUNKS
	startIndex = chunkIndex * chunkSize
	endIndex = startIndex + chunkSize
	if chunkIndex == CHUNKS-1 {
		endIndex = totalLength
	}
	return startIndex, endIndex
}

// maxChunks находит максимальное значение слайса, разделив его на CHUNKS частей
// и обрабатывая каждую часть в отдельной горутине.
func maxChunks(slice []int) int {
	if len(slice) == 0 {
		return 0
	}

	partMax := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		startIndex, endIndex := chunkBounds(len(slice), i)

		wg.Add(1)
		go func(part []int, index int) {
			defer wg.Done()
			partMax[index] = maximum(part)
		}(slice[startIndex:endIndex], i)
	}
	wg.Wait()

	return maximum(partMax)
}

// measureDuration засекает суммарную длительность runs вызовов fn
// и возвращает среднюю длительность одного вызова в микросекундах.
// Многократный прогон компенсирует грубую гранулярность таймера в Windows.
func measureDuration(fn func(), runs int) int64 {
	start := time.Now()
	for i := 0; i < runs; i++ {
		fn()
	}
	return time.Since(start).Microseconds() / int64(runs)
}

func main() {
	fmt.Printf("Генерация %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)

	var maxSingle, maxMulti int
	const runs = 10

	singleDuration := measureDuration(func() {
		maxSingle = maximum(data)
	}, runs)
	multiDuration := measureDuration(func() {
		maxMulti = maxChunks(data)
	}, runs)

	fmt.Printf("Однопоточный поиск: максимум %d, время %d мкс\n", maxSingle, singleDuration)
	fmt.Printf("Многопоточный поиск (%d потоков): максимум %d, время %d мкс\n", CHUNKS, maxMulti, multiDuration)
}
