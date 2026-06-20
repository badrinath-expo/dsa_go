package main
import "fmt"

func genSubsets(i int, nums []int, subset []int, subsets *[][]int){
    if i == len(nums) {
        fmt.Println("nums",i)
        *subsets = append(*subsets, subset);
        return;
    }
    
    
    subset = append(subset,nums[i]);
    genSubsets(i+1,nums,subset,subsets);
    subset = subset[:(len(subset)-1)];
    genSubsets(i+1,nums,subset,subsets);
    
}

func main() {
    
    nums := []int{1,2,3};
    
    subset:=[]int{}
    subsets:= [][]int{}
    i:=0;
    genSubsets(i,nums,subset,&subsets)
    
    fmt.Println(len(subsets))
    
    for _, s := range subsets {
        for _,ele:= range s{
            fmt.Print(ele)
        }
        fmt.Println()
    }
        
    
	fmt.Printf("Hello, World!")
}
