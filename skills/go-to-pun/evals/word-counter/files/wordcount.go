package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

type Result struct {
	Word  string `json:"word"`
	Count int    `json:"count,omitempty"`
}

type Counter struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewCounter() *Counter {
	return &Counter{counts: make(map[string]int)}
}

func (c *Counter) Add(w string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[w]++
}

func worker(lines <-chan string, c *Counter, wg *sync.WaitGroup) {
	defer wg.Done()
	for line := range lines {
		for _, w := range strings.Fields(line) {
			w = strings.ToLower(strings.Trim(w, ".,!?"))
			if w != "" && !strings.HasPrefix(w, "#") {
				c.Add(w)
			}
		}
	}
}

func top(c *Counter, n int) []Result {
	var res []Result
	for w, k := range c.counts {
		if k > 1 {
			res = append(res, Result{Word: w, Count: k})
		}
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Count != res[j].Count {
			return res[i].Count > res[j].Count
		}
		return res[i].Word < res[j].Word
	})
	if len(res) > n {
		res = res[:n]
	}
	return res
}

func main() {
	text := []string{
		"The cat sat on the mat.",
		"The dog sat on the log!",
		"A cat and a dog, the end.",
	}
	lines := make(chan string)
	c := NewCounter()
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(lines, c, &wg)
	}
	go func() {
		for _, l := range text {
			lines <- l
		}
		close(lines)
	}()
	wg.Wait()
	out, err := json.Marshal(top(c, 4))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
