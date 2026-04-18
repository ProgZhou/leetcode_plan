package main

func main() {

}

type WordsFrequency struct {
	book []string
	hash map[string]int
}

func Constructor(book []string) WordsFrequency {
	frequency := make(map[string]int, 0)
	for _, v := range book {
		if count, ok := frequency[v]; ok {
			count = count + 1
			frequency[v] = count
		} else {
			frequency[v] = 1
		}
	}
	return WordsFrequency{
		book: book,
		hash: frequency,
	}
}

func (this *WordsFrequency) Get(word string) int {
	return this.hash[word]
}
