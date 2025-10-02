package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Employee struct {
	Name  string
	Count int
}

func (e *Employee) HandleItem(item Item) {
	fmt.Println(e.Name, "start handle ", item.Name())
	item.Process()
	fmt.Println(e.Name, "finish handle ", item.Name())
}

type Item1 struct {
}

func (i *Item1) Process()     { time.Sleep(time.Millisecond * 300) }
func (i *Item1) Name() string { return "Item1" }

type Item2 struct{}

func (i *Item2) Process()     { time.Sleep(time.Millisecond * 800) }
func (i *Item2) Name() string { return "Item2" }

type Item3 struct{}

func (i *Item3) Process()     { time.Sleep(time.Millisecond * 1900) }
func (i *Item3) Name() string { return "Item3" }

type Item interface {
	Process()
	Name() string
}

func randomItems() []Item {
	items := make([]Item, 30)
	for i := 0; i < 3; i++ {
		var item Item
		switch i {
		case 0:
			item = &Item1{}
		case 1:
			item = &Item2{}
		case 2:
			item = &Item3{}
		}
		for j := 0; j < 10; j++ {
			items[i*10+j] = item
		}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < len(items); i++ {
		j := r.Intn(len(items))
		items[i], items[j] = items[j], items[i]
	}

	return items
}

func main() {

	items := randomItems()
	employees := make([]Employee, 5)
	for i := 0; i < 5; i++ {
		employees[i] = Employee{Name: fmt.Sprintf("Employee %d", i+1)}
	}
	tasks := make(chan Item, len(items))

	var wg sync.WaitGroup
	startTime := time.Now()
	for i := range employees {
		wg.Add(1)
		go func(emp *Employee) {
			defer wg.Done()
			for item := range tasks {
				emp.HandleItem(item)
				emp.Count++
			}
		}(&employees[i])
	}

	go func() {
		for _, item := range items {
			tasks <- item
		}
		close(tasks)

	}()
	wg.Wait()
	endTime := time.Now()
	fmt.Println("Total time: ", endTime.Sub(startTime))
	for _, emp := range employees {
		fmt.Println(emp.Name, "handle ", emp.Count, "items")
	}
}
