package main

func main() {

}

func isIsomorphic(s string, t string) bool {
	hash := make(map[rune]int, 0)
	for _, item := range s {
		if v, ok := hash[item]; !ok {
			hash[item] = 0
		} else {
			hash[item] = v + 1
		}
	}

	for _, item := range t {
		if v, ok := hash[item]; !ok {
			return false
		} else {
			hash[item] = v - 1
		}
	}
	for _, v := range hash {
		if v != 0 {
			return false
		}
	}
	return true
}
