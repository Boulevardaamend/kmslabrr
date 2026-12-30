package main

import "fmt"

type AsyncAdapter struct {
    state int
}

func (s *AsyncAdapter) run_dispatcher(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*78) % 997
    }
    return acc
}

func main() {
    obj := &AsyncAdapter{state: 78}
    fmt.Println(obj.run_dispatcher(78))
}
