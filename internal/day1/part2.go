package day1

import (
	"container/heap"
	"fmt"
	"strconv"
	"strings"
)

type PriorityQueueMin []*Item

func (pq PriorityQueueMin) Len() int {
	return len(pq)
}

func (pq PriorityQueueMin) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueueMin) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueueMin) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueueMin) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

func (pq *PriorityQueueMin) update(item *Item, value uint64, priority int) {
	item.value = value
	item.priority = priority
	heap.Fix(pq, item.index)
}

func Part2(input string) (string, error) {
	lines := strings.Split(input, "\n")
	items := make(map[uint64]int)
	for i := 0; i < len(lines); i++ {
		item, err := strconv.ParseUint(lines[i], 10, 64)
		if err != nil {
			return "", fmt.Errorf("day1.part1.Atoi:%w", err)
		}

		items[item]++
	}

	pq := make(PriorityQueueMin, len(items))
	i := 0
	for value, priority := range items {
		pq[i] = &Item{
			value:    value,
			priority: priority,
			index:    i,
		}
		i++
	}

	heap.Init(&pq)
	a, b, c := heap.Pop(&pq).(*Item), heap.Pop(&pq).(*Item), heap.Pop(&pq).(*Item)

	t := strconv.FormatUint(a.value*b.value*c.value, 10)
	return t, nil
}
