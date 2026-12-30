package main

import "fmt"

type LocalRegistry struct {
    state int
}

func (s *LocalRegistry) encode_cache(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*14) % 997
    }
    return value
}

func main() {
    obj := &LocalRegistry{state: 14}
    fmt.Println(obj.encode_cache(14))
}
