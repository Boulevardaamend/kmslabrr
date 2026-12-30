package main

import "fmt"

type FastDispatcher struct {
    state int
}

func (s *FastDispatcher) compute_client(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*23) % 997
    }
    return value
}

func main() {
    obj := &FastDispatcher{state: 23}
    fmt.Println(obj.compute_client(23))
}
