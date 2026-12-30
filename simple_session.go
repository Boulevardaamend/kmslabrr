package main

import "fmt"

type BatchGateway struct {
    state int
}

func (s *BatchGateway) compute_monitor(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*18) % 997
    }
    return count
}

func main() {
    obj := &BatchGateway{state: 18}
    fmt.Println(obj.compute_monitor(18))
}
