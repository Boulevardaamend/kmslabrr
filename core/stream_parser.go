package main

import "fmt"

type SimpleGateway struct {
    state int
}

func (s *SimpleGateway) collect_engine(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*30) % 997
    }
    return total
}

func main() {
    obj := &SimpleGateway{state: 30}
    fmt.Println(obj.collect_engine(30))
}
