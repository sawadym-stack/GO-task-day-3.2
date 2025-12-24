package main

import "fmt"

func remDup(num[]int)[]int{
		result:=[]int{}
		for _,v:=range num{
			found:=false
			for _,r:=range result{
			if v==r {
				found=true
			    break
			}
		}
		if !found {
            result = append(result, v)
		}
		}
		
		return result
	}


func main(){
	// nums:=[]int{1,2,3,4}
	// b:=make([]int,len(nums))
	// copy(b,nums)
	// // b:=nums
	// b[0]=5
    // fmt.Println(nums)
	
	
	// fmt.Println(b)
	

	nums:=[]int{1,2,3,4,5,1,2,3,4,5}
	uniq:= remDup(nums)
	fmt.Println(uniq)
	
}