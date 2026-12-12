// the declared heap type must implement the container/heap interface
type Heap []int

func (h Heap) Len() int {return len(h)}
func (h Heap) Less(i, j int) bool { return h[i] < h[j]}
func (h Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i]}

func (h*Heap) Push(v any) {
	*h = append(*h, v.(int))
}

func (h*Heap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

type KthLargest struct {
    k int    
    heap *Heap
}

func Constructor(k int, nums []int) KthLargest {
    h:= &Heap{}
	heap.Init(h)
	kl := KthLargest{k:k, heap:h}
	for _, n := range nums{
		kl.Add(n)
	}

	return kl
}


func (this *KthLargest) Add(val int) int {
   if this.heap.Len() < this.k {
		heap.Push(this.heap, val)
   } else if val > (*this.heap)[0]{
	// replace the smalles of the top k woth the new larger one
	(*this.heap)[0] = val
	heap.Fix(this.heap, 0)
   }

   return (*this.heap)[0]
}