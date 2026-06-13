package main
import (
    "fmt"
    "errors"
)   

type Stack[T any] struct {
    items []T
}

func(s *Stack[T]) push(item T){
    s.items = append(s.items, item);
}

func(s *Stack[T]) pop() (T,error) {
    var zero T;
    if(len(s.items) == 0){
        return zero, errors.New("stack is empty")
    }
    
    item := s.items[len(s.items)-1];
    s.items = s.items[:len(s.items)-1];
    
    return item, nil;
    
}


func(s *Stack[T]) top() (T,error){
    var zero T;
    if (len(s.items) == 0) {
        return zero, errors.New("stack is empty");
    }
    
    return s.items[len(s.items)-1],nil;
}

func(s *Stack[T]) isEmpty() bool {
    return len(s.items) == 0;
}

func(s *Stack[T]) size() int {
    return len(s.items);
}

func main() {
    stack := Stack[int]{};
    
    stack.push(10);
    stack.push(20);
    stack.push(30);
    
    top,_ := stack.top();
    fmt.Println(top);
    stack.pop();
    top,_ = stack.top();
    fmt.Println(top);
}
