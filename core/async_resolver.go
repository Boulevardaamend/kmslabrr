package main

import "fmt"

type AtomicBuffer struct {
    state int
}

func (s *AtomicBuffer) handle_gateway(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*22) % 997
    }
    return acc
}

func main() {
    obj := &AtomicBuffer{state: 22}
    fmt.Println(obj.handle_gateway(22))
}
