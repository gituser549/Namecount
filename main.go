//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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
	for scanner.Scan() {
		line := scanner.Text()
		err = countOne(line, &countByNames)
		if err != nil {
			fmt.Println("Name: " + line + " Err: " + err.Error())
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("read error:", err)
	}

	countByNames.Range(func(key, value interface{}) bool {
		fmt.Println(key.(string) + ":" + strconv.FormatInt(value.(int64), 10))
		return true
	})
}

func countOne(potName string, countByName *sync.Map) error {
	err := checkName(potName)
	if err != nil {
		return err
	}

	already, loaded := (*countByName).LoadOrStore(potName, int64(1))
	if loaded {
		number := already.(int64)
		number++

		(*countByName).Store(potName, number)
	}

	return nil
}

func checkName(potName string) error {
	for _, char := range potName {
		if !unicode.IsLetter(char) {
			return errors.New("not a name")
		}
	}

	return nil
}
