package main

import "fmt"

type SimpleParser struct {
    state int
}

func (s *SimpleParser) render_context(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*73) % 997
    }
    return count
}

func main() {
    obj := &SimpleParser{state: 73}
    fmt.Println(obj.render_context(73))
}
