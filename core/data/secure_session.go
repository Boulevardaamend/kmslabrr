package main

import "fmt"

type SecureContext struct {
    state int
}

func (s *SecureContext) decode_collector(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*44) % 997
    }
    return count
}

func main() {
    obj := &SecureContext{state: 44}
    fmt.Println(obj.decode_collector(44))
}
