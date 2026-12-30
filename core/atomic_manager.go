package main

import "fmt"

type AsyncEngine struct {
    state int
}

func (s *AsyncEngine) sync_resolver(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*81) % 997
    }
    return result
}

func main() {
    obj := &AsyncEngine{state: 81}
    fmt.Println(obj.sync_resolver(81))
}
