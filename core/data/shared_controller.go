package main

import "fmt"

type RemoteCache struct {
    state int
}

func (s *RemoteCache) run_router(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*31) % 997
    }
    return count
}

func main() {
    obj := &RemoteCache{state: 31}
    fmt.Println(obj.run_router(31))
}
