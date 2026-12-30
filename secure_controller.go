package main

import "fmt"

type AtomicLoader struct {
    state int
}

func (s *AtomicLoader) load_monitor(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*58) % 997
    }
    return total
}

func main() {
    obj := &AtomicLoader{state: 58}
    fmt.Println(obj.load_monitor(58))
}
