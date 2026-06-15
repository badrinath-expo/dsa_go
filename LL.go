package main
import "fmt"

type Node[T any] struct {
    data T
    next *Node[T]
}

type LinkedList[T any] struct {
    head *Node[T]
}

func(ll *LinkedList[T]) Insert(data T) *Node[T] {

    newNode := Node[T]{};
    newNode.data = data;
    if ll.head == nil {
        ll.head = &newNode
        return ll.head;
    }
    
    newNode.next = ll.head;
    ll.head = &newNode;
    
    return ll.head;
}

func(ll *LinkedList[T]) PrintLL() {
    ptr:= ll.head;
    for ptr!= nil {
        fmt.Print(ptr.data)
        ptr = ptr.next;
    }
    fmt.Println()
}

func(ll *LinkedList[T]) DeleteAtIndex(index int) {
    ptr:= ll.head;
    
    if index <0 {
        fmt.Println("invalid index to delete");
    }
    
    if index == 0 {
        ll.head = ll.head.next;
        return;
    }
    
    
    for i:=0; ptr!= nil; i++ {
        if i == index-1 {
            break;
        }
        ptr = ptr.next;
    }
    
    if i!=index-1{
           fmt.Println("invalid index to delete")
    }
 
 //index 0   mid    last
    next := ptr.next;
    ptr.next = next.next;
}


func main() {                                                
    ll := LinkedList[int]{}
    
    
    ll.Insert(5);
    ll.Insert(10);
    ll.Insert(30);
    
    ll.DeleteAtIndex(0)
    
	ll.PrintLL();
}
