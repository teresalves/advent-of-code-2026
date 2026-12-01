package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
) 
 
func main() {  

	f, err := os.Open("input.txt")
	
	if err != nil {
		log.Fatal(err)
   	}

	defer f.Close()
	m := make(map[string]int)
	scanner := bufio.NewScanner(f)

	
	for scanner.Scan() {
		value := scanner.Text()
		if(m[value] == 0) {
			m[value] = 1
		} else {
			m[value]++
		}
	}
	keys := make([]string, 0, len(m))

    for key := range m {
        keys = append(keys, key)
    }

    sort.SliceStable(keys, func(i, j int) bool{
        return m[keys[i]] < m[keys[j]]
    })
	fmt.Println(keys)

	value0, _ := strconv.Atoi(keys[0])
	value1, _ := strconv.Atoi(keys[1])
	value2, _ := strconv.Atoi(keys[2])
	

	fmt.Println(value0*value1*value2)
}