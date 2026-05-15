package namecount

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func ShowResults(w io.Writer, countByNames *sync.Map) error {
	keys := make([]string, 0)

	countByNames.Range(func(key, value any) bool {
		keys = append(keys, key.(string))
		return true
	})

	counts, namesByCounts, err := buildReversedMap(keys, countByNames)
	if err != nil {
		return fmt.Errorf("buildReversedMap: %w", err)
	}

	c := collate.New(language.Russian)
	for _, count := range counts {
		names := namesByCounts[count]

		sort.Slice(names, func(i, j int) bool {
			return c.CompareString(names[i], names[j]) < 0
		})

		for _, name := range names {
			_, err = w.Write([]byte(name + ":" + strconv.FormatInt(count, 10) + "\n"))
			if err != nil {
				return fmt.Errorf("writer write: %w", err)
			}
		}
	}

	return nil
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
