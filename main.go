package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"unicode"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func main() {
	workersNum := 20

	file, err := os.Open("names.txt")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	countByNames := sync.Map{}

	jobs := make(chan string)
	var wg sync.WaitGroup

	for i := 0; i < workersNum; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for line := range jobs {
				err := countOne(line, &countByNames)
				if err != nil {
					fmt.Println("Name: " + line + " Err: " + err.Error())
				}
			}
		}()
	}

	for scanner.Scan() {
		jobs <- scanner.Text()
	}

	close(jobs)
	wg.Wait()

	keys := make([]string, 0)

	countByNames.Range(func(key, value any) bool {
		keys = append(keys, key.(string))
		return true
	})

	if err := scanner.Err(); err != nil {
		fmt.Println("read error:", err)
	}

	counts, namesByCounts, err := buildReversedMap(keys, &countByNames)
	if err != nil {
		fmt.Println("buildReversedMap error:", err)
		return
	}

	c := collate.New(language.Russian)
	for _, count := range counts {
		names := namesByCounts[count]

		sort.Slice(names, func(i, j int) bool {
			return c.CompareString(names[i], names[j]) < 0
		})

		for _, name := range names {
			fmt.Println(name + ":" + strconv.FormatInt(count, 10))
		}
	}
}

func buildReversedMap(keys []string, countByName *sync.Map) ([]int64, map[int64][]string, error) {
	namesByCount := make(map[int64][]string)
	countsSorted := make([]int64, 0, len(keys))
	checkCountExist := make(map[int64]bool)

	for _, key := range keys {
		rawCount, ok := countByName.Load(key)
		if !ok {
			return nil, nil, errors.New(key + " not found")
		}

		atomicCount, ok := rawCount.(*atomic.Int64)
		if !ok {
			return nil, nil, errors.New(key + " not found")
		}

		count := atomicCount.Load()

		namesSlice, ok := namesByCount[count]
		if namesSlice == nil {
			namesByCount[count] = make([]string, 0)
		}

		namesSlice = append(namesSlice, key)
		namesByCount[count] = namesSlice

		if !checkCountExist[count] {
			checkCountExist[count] = true
			countsSorted = append(countsSorted, count)
		}
	}

	sort.Slice(countsSorted, func(i, j int) bool {
		return countsSorted[i] > countsSorted[j]
	})

	return countsSorted, namesByCount, nil
}

func countOne(potName string, countByName *sync.Map) error {
	err := checkName(potName)
	if err != nil {
		return err
	}

	already, loaded := (*countByName).LoadOrStore(potName, newAtomicInt64(1))
	if loaded {
		number := already.(*atomic.Int64)
		number.Add(1)

		return nil
	}

	return nil
}

func newAtomicInt64(v int64) *atomic.Int64 {
	c := &atomic.Int64{}
	c.Store(v)
	return c
}

func checkName(potName string) error {
	for _, char := range potName {
		if !unicode.IsLetter(char) {
			return errors.New("not a name")
		}
	}

	return nil
}
