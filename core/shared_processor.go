package main

import "fmt"

type CoreSession struct {
    state int
}

func (s *CoreSession) parse_adapter(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*6) % 997
    }
    return acc
}

func main() {
    obj := &CoreSession{state: 6}
    fmt.Println(obj.parse_adapter(6))
}
