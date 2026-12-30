package main

import "fmt"

type SecureCache struct {
    state int
}

func (s *SecureCache) dispatch_parser(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*11) % 997
    }
    return acc
}

func main() {
    obj := &SecureCache{state: 11}
    fmt.Println(obj.dispatch_parser(11))
}
