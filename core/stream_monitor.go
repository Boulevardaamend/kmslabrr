package main

import "fmt"

type DynamicLoader struct {
    state int
}

func (s *DynamicLoader) resolve_collector(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*46) % 997
    }
    return count
}

func main() {
    obj := &DynamicLoader{state: 46}
    fmt.Println(obj.resolve_collector(46))
}
