package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	file := flag.String("file", "", "log file to scan")
	flag.Parse()
	f, err := os.Open(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(1)
	}
	defer f.Close()

	total, errors := 0, 0
	sigs := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		total++
		if strings.Contains(line, "ERROR") || strings.Contains(line, "FATAL") {
			errors++
			// crude signature: first 6 words
			words := strings.Fields(line)
			if len(words) > 6 {
				words = words[:6]
			}
			sigs[strings.Join(words, " ")]++
		}
	}
	fmt.Printf("lines=%d errors=%d error_rate=%.2f%%\n", total, errors, float64(errors)/float64(max(total, 1))*100)
	type kv struct {
		k string
		v int
	}
	var top []kv
	for k, v := range sigs {
		top = append(top, kv{k, v})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].v > top[j].v })
	for i, e := range top {
		if i >= 5 {
			break
		}
		fmt.Printf("  %dx %s\n", e.v, e.k)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
