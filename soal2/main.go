package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// input jumlah keluarga
	fmt.Print("input the number of families: ")
	scanner.Scan()
	n, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}

	// input anggota keluarga
	fmt.Print("input the number of members in the family (separated by a space): ")
	scanner.Scan()
	inputMembers := strings.Fields(scanner.Text())

	// harus sm dengan n
	if len(inputMembers) != n {
		fmt.Println("Input must be equal with count of family")
		return
	}

	members := make([]int, n)
	for i, s := range inputMembers {
		val, _ := strconv.Atoi(s)
		members[i] = val
	}

	// sort descending
	sort.Slice(members, func(i, j int) bool {
		return members[i] > members[j]
	})

	busCount := 0
	left := 0
	right := n - 1

	for left <= right {
		if left == right {
			// Sisa satu keluarga terakhir
			busCount++
			break
		}

		if members[left]+members[right] <= 4 {
			busCount++
			left++
			right--
		} else {
			busCount++
			left++
		}
	}

	fmt.Printf("Minimum bus required is: %d\n", busCount)
}