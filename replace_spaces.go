package main

import (
	"fmt"
)

func main() {
	S := "ds sdfs afs sdfa dfssf asdf             "
	spaces := replaceSpaces(S, 27)
	fmt.Println(spaces)
}

//splits := strings.Split(S[0:length], " ")
//newString := ""
//for i := 0; i < len(splits); i++ {
//	newString += splits[i]
//	if i != len(splits)-1 {
//		newString += "%20"
//	}
//}
//return newString
func replaceSpaces(S string, length int) string {
	i, j := length-1, len(S)-1
	newString := make([]byte, len(S))
	for i >= 0 {
		if S[i] == ' ' {
			newString[j] = '0'
			j--
			newString[j] = '2'
			j--
			newString[j] = '%'
			j--
		} else {
			newString[j] = S[i]
			j--
		}
		i--
	}
	return string(newString[j+1:])
}
