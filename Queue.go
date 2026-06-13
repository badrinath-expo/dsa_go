package main
import (
    "fmt"
    "errors"
)   

type Queue[T any] struct {
    items []T
}

func(s *Queue[T]) Enqueue(item T){
    s.items = append(s.items, item);
}

func(s *Queue[T]) Dequeue() (T,error) {
    var zero T;
    if(len(s.items) == 0){
        return zero, errors.New("queue is empty")
    }
    
    item := s.items[0];
    s.items = s.items[1:];
    
    return item, nil;
    
}


func(s *Queue[T]) front() (T,error){
    var zero T;
    if (len(s.items) == 0) {
        return zero, errors.New("queue is empty");
    }
    
    return s.items[0],nil;
}

func(s *Queue[T]) isEmpty() bool {
    return len(s.items) == 0;
}

func(s *Queue[T]) size() int {
    return len(s.items);
}

func main() {
    q := Queue[int]{};
    
    q.Enqueue(10);
    q.Enqueue(20);
    q.Enqueue(30);
    
    f,_ := q.front();
    fmt.Println(f);
    q.Dequeue();
    f,_ = q.front();
    fmt.Println(f);
}
