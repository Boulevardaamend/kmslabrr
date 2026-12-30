package main

import "fmt"

type SimpleLoader struct {
    state int
}

func (s *SimpleLoader) flush_session(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*87) % 997
    }
    return acc
}

func main() {
    obj := &SimpleLoader{state: 87}
    fmt.Println(obj.flush_session(87))
}
