package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run statistics.go <file>")
		return
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	var nums []float64
	for sc.Scan() {
		n, err := strconv.ParseFloat(sc.Text(), 64)
		if err != nil {
			fmt.Println("Invalid number:", sc.Text())
			return
		}
		nums = append(nums, n)
	}
	if len(nums) == 0 {
		fmt.Println("No numbers!")
		return
	}

	fmt.Printf("Average: %.0f\n", math.Round(avg(nums)))
	fmt.Printf("Median: %.0f\n", math.Round(med(nums)))
	fmt.Printf("Variance: %.0f\n", math.Round(varr(nums)))
	fmt.Printf("Std Dev: %.0f\n", math.Round(std(nums)))
}

func avg(a []float64) float64 {
	var s float64
	for _, v := range a {
		s += v
	}
	return s / float64(len(a))
}

func med(a []float64) float64 {
	sort.Float64s(a)
	n := len(a)
	if n%2 == 1 {
		return a[n/2]
	}
	return (a[n/2-1] + a[n/2]) / 2
}

func varr(a []float64) float64 {
	m := avg(a)
	var s float64
	for _, v := range a {
		d := v - m
		s += d * d
	}
	return s / float64(len(a)-1)
}

func std(a []float64) float64 {
	return math.Sqrt(varr(a))
}
