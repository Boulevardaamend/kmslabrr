package main

import "fmt"

type DynamicGateway struct {
    state int
}

func (s *DynamicGateway) dispatch_session(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*79) % 997
    }
    return value
}

func main() {
    obj := &DynamicGateway{state: 79}
    fmt.Println(obj.dispatch_session(79))
}
