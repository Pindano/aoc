package main

import(
	"fmt"
	"os"
	"log"
	"strings"
	"sort"
	"strconv"

)

func main(){
	load_numbers, err := os.ReadFile("../ids")
	if err != nil {
		log.Fatal(err)
	}
	numbers := strings.Fields(string(load_numbers))
	
	numbers_map := make(map[string]int)

	for _, number := range numbers {
		numbers_map[number]++
	}
	fmt.Println(numbers_map)
	type entry struct {
		number string
		count  int
	}

	entries := make([]entry, 0, len(numbers_map))
	for number, count := range numbers_map {
		entries = append(entries, entry{number, count})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count < entries[j].count
		}
		return entries[i].number < entries[j].number
	})

	product := 1
	for i := 0; i < 3; i++ {
		num, err := strconv.Atoi(entries[i].number)
		if err != nil {
			return
		}
		product *= num
	}

	fmt.Println(product)
 

	
}
