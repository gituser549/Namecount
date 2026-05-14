//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"sync"
	"unicode"
)

func main() {
	file, err := os.Open("names.txt")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	countByNames := sync.Map{}
	keys := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		isNew, err := countOne(line, &countByNames)
		if err != nil {
			fmt.Println("Name: " + line + " Err: " + err.Error())
		} else if isNew {
			keys = append(keys, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("read error:", err)
	}

	counts, namesByCounts, err := buildReversedMap(keys, countByNames)
	if err != nil {
		fmt.Println("buildReversedMap error:", err)
		return
	}

	for _, count := range counts {
		for _, name := range namesByCounts[count] {
			fmt.Println(name + ":" + strconv.FormatInt(int64(count), 10))
		}
	}
}

func buildReversedMap(keys []string, countByName sync.Map) ([]int64, map[int64][]string, error) {
	namesByCount := make(map[int64][]string)
	countsSorted := make([]int64, 0, len(keys))
	checkCountExist := make(map[int64]bool)

	for _, key := range keys {
		count, ok := countByName.Load(key)
		if !ok {
			return nil, nil, errors.New(key + " not found")
		}

		namesSlice, ok := namesByCount[count.(int64)]
		if namesSlice == nil {
			namesByCount[count.(int64)] = make([]string, 0)
		}

		namesSlice = append(namesSlice, key)
		namesByCount[count.(int64)] = namesSlice

		if !checkCountExist[count.(int64)] {
			checkCountExist[count.(int64)] = true
			countsSorted = append(countsSorted, count.(int64))
		}
	}

	sort.Slice(countsSorted, func(i, j int) bool {
		return countsSorted[i] < countsSorted[j]
	})

	return countsSorted, namesByCount, nil
}

func countOne(potName string, countByName *sync.Map) (bool, error) {
	err := checkName(potName)
	if err != nil {
		return false, err
	}

	already, loaded := (*countByName).LoadOrStore(potName, int64(1))
	if loaded {
		number := already.(int64)
		number++

		(*countByName).Store(potName, number)

		return false, nil
	}

	return true, nil
}

func checkName(potName string) error {
	for _, char := range potName {
		if !unicode.IsLetter(char) {
			return errors.New("not a name")
		}
	}

	return nil
}
