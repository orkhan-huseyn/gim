package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Status int

const (
	InStock Status = iota
	LowStock
	OutOfStock
)

func (s Status) String() string {
	switch s {
	case InStock:
		return "InStock"
	case LowStock:
		return "LowStock"
	default:
		return "OutOfStock"
	}
}

type Item struct {
	Name  string
	Qty   int
	Price float64
}

var ErrBadLine = errors.New("bad line")

func parseLine(line string) (*Item, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("parse %q: %w", line, ErrBadLine)
	}
	qty, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("qty of %s: %w", parts[0], err)
	}
	price, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return nil, err
	}
	return &Item{Name: parts[0], Qty: qty, Price: price}, nil
}

func status(it *Item) Status {
	if it.Qty == 0 {
		return OutOfStock
	} else if it.Qty < 5 {
		return LowStock
	}
	return InStock
}

func main() {
	lines := []string{"apple,10,0.5", "pear,3,0.75", "plum,0,1.2", "oops", "kiwi,x,1"}
	seen := map[string]struct{}{}
	var items []*Item
	for _, l := range lines {
		it, err := parseLine(l)
		if err != nil {
			fmt.Println("skip:", err, errors.Is(err, ErrBadLine))
			continue
		}
		if _, ok := seen[it.Name]; ok {
			continue
		}
		seen[it.Name] = struct{}{}
		items = append(items, it)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	total := 0.0
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		total += float64(it.Qty) * it.Price
		fmt.Printf("%-6s %3d %s\n", it.Name, it.Qty, status(it))
	}
	fmt.Println(fmt.Sprintf("total: %.2f", total))
}
