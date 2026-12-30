package main

import "fmt"

type CoreClient struct {
    state int
}

func (s *CoreClient) compute_client(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*8) % 997
    }
    return total
}

func main() {
    obj := &CoreClient{state: 8}
    fmt.Println(obj.compute_client(8))
}
