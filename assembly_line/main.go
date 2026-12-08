package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Employee struct {
	ID     int
	Finish int
}

func (e *Employee) Work(jobs <-chan Item) {
	for item := range jobs {
		fmt.Printf("員工 %d 開始處理 %T %+v\n", e.ID, item, item)
		item.Process()
		e.Finish++
		fmt.Printf("員工 %d 結束處理 %T %+v\n", e.ID, item, item)
	}
}

type Item1 struct {
	ID int
}

func (Item1) Process() { time.Sleep(100 * time.Millisecond) }

type Item2 struct {
	ID int
}

func (Item2) Process() { time.Sleep(200 * time.Millisecond) }

type Item3 struct {
	ID int
}

func (Item3) Process() { time.Sleep(300 * time.Millisecond) }

type Item interface {
	// Process 這是一個耗時操作
	Process()
}

func main() {
	items := make([]Item, 0, 30)
	for id := 1; id <= 10; id++ {
		items = append(items, Item1{ID: id}, Item2{ID: id}, Item3{ID: id})
	}

	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	jobs := make(chan Item)
	employees := make([]Employee, 5)
	var wg sync.WaitGroup

	start := time.Now()

	for i := range employees {
		employees[i].ID = i + 1
		wg.Add(1)
		go func(e *Employee) {
			defer wg.Done()
			e.Work(jobs)
		}(&employees[i])
	}

	for _, item := range items {
		jobs <- item
	}

	close(jobs)
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("總耗時 %v\n", elapsed)

	for _, e := range employees {
		fmt.Printf("員工 %d 共處理 %d 件\n", e.ID, e.Finish)
	}
}
