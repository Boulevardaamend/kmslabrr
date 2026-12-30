package main

import "fmt"

type SharedResolver struct {
    state int
}

func (s *SharedResolver) decode_engine(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*67) % 997
    }
    return count
}

func main() {
    obj := &SharedResolver{state: 67}
    fmt.Println(obj.decode_engine(67))
}
