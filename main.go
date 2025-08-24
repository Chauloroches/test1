package main

import "fmt"

// Search and Replace using byte

// func SearchAndReplace() string {
// 	if len(os.Args) != 4 || len(os.Args[2]) != 1 || len((os.Args[3])) != 1 {
// 		return ""
// 	}
// 	input := os.Args[1]
// 	oldChar := os.Args[2][0]
// 	newChar := os.Args[3][0]

// 	result := make([]byte, len(input))

// 	for i := 0; i < len(input); i++ {
// 		if input[i] == oldChar {
// 			result[i] = newChar
// 		} else {
// 			result[i] = input[i]
// 		}
// 	}
// 	return string(result)
// }

// Search and replace using rune

// func SearchAndReplace() string {
// 	if len(os.Args) != 4 || len([]rune(os.Args[2])) != 1 || len([]rune(os.Args[3])) != 1 {
// 		return ""
// 	}
// 	input := []rune(os.Args[1])
// 	oldChar := []rune(os.Args[2])[0]
// 	newChar := []rune(os.Args[3])[0]

// 	result := make([]rune, len(input))

// 	for i := 0; i < len(input); i++ {
// 		if input[i] == oldChar {
// 			result[i] = newChar
// 		} else {
// 			result[i] = input[i]
// 		}
// 	}
// 	return string(result)
// }

// func main() {
// 	if output := SearchAndReplace(); output != "" {
// 		fmt.Println(output)
// 	}
// }

// digit length

// func DigitLen(n, base int) int {
// 	if base < 2 || base > 36 {
// 		return -1
// 	}

// 	if n < 0 {
// 		n = -n
// 	}

// 	if n == 0 {
// 		return 1
// 	}
// 	count := 0

// 	for n > 0 {
// 		n /= base
// 		count++
// 	}
// 	return count
// }

// func main() {
// 	fmt.Println(DigitLen(50, 10))
// 	fmt.Println(DigitLen(100, 2))
// 	fmt.Println(DigitLen(-100, 16))
// 	fmt.Println(DigitLen(100, -1))
// }

// Retainfirsthalf and lasthalf

// func RetainFirstHalf(str string) string {
// 	start := 0
// 	end := len(str) - 1

// 	for start <= end && str[start] == ' ' {
// 		start++
// 	}

// 	for end >= start && str[end] == ' ' {
// 		end--
// 	}

// 	trimmed := str[start : end+1]

// 	if start == 1 {
// 		return trimmed
// 	}

// 	half := len(trimmed) / 2
// 	return trimmed[half:]
// }

// func main() {
// 	fmt.Println(RetainFirstHalf("This is the first half This is the 2nd half"))
// 	fmt.Println(RetainFirstHalf("     A"))
// 	fmt.Println(RetainFirstHalf(""))
// 	fmt.Println(RetainFirstHalf("HelloWorld"))
// }

// Repeat alphabet
// func RepeatAlpha(s string) string {
// 	// result := []rune{}
// 	var result []rune

// 	for _, r := range s {
// 		var repeat int

// 		if r >= 'a' && r <= 'z' {
// 			repeat = int(r - 'a' + 1)
// 		} else if r >= 'A' && r <= 'Z' {
// 			repeat = int(r - 'A' + 1)
// 		} else {
// 			result = append(result, r)
// 			continue
// 		}
// 		for i := 0; i < repeat; i++ {
// 			result = append(result, r)
// 		}
// 	}
// 	return string(result)
// }

// func main() {
// 	args := os.Args[1:]
// 	if len(args) != 1 {
// 		return
// 	}
// 	s := args[0]

// 	for _, char := range s {
// 		if char >= 'a' && char <= 'z' {
// 			for i := 'a'; i <= char; i++ {
// 				os.Stdout.WriteString(string(char))
// 			}
// 		} else if char >= 'A' && char <= 'Z' {
// 			for i := 'A'; i <= char; i++ {
// 				os.Stdout.WriteString(string(char))
// 			}
// 		} else {
// 			os.Stdout.WriteString(string(char))
// 		}
// 	}
// 	os.Stdout.WriteString("\n")
// }

// func main() {
// 	fmt.Println(RepeatAlpha("abc"))
// 	fmt.Println(RepeatAlpha("Choumi."))
// 	fmt.Println(RepeatAlpha(""))
// 	fmt.Println(RepeatAlpha("abacadaba 01!"))
// }

// func CamelToSnakeCase(s string) string {
// 	if s == "" {
// 		return s
// 	}
// 	lastUpper := false

// 	for i, r := range s {
// 		switch {
// 		case (r < 'A' || r > 'z') && (r < 'a' || r > 'z'):
// 			return s
// 		case i > 0 && lastUpper && r >= 'A' && r <= 'Z':
// 			return s
// 		}
// 		lastUpper = r >= 'A' && r <= 'Z'
// 	}

// 	out := []rune{}

// 	for i, r := range s {
// 		if i > 0 && r >= 'A' && r <= 'Z' {
// 			out = append(out, '_')
// 		}
// 		out = append(out, r)
// 	}
// 	return string(out)
// }

// func main() {
// 	fmt.Println(CamelToSnakeCase("HelloWorld"))
// 	fmt.Println(CamelToSnakeCase("helloWorld"))
// 	fmt.Println(CamelToSnakeCase("camelCase"))
// 	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
// 	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
// 	fmt.Println(CamelToSnakeCase("hey2"))
// }

func FromTo(from, to int) string {
	if from < 0 || from > 99 || to < 0 || to > 99 {
		return "Invalid\n"
	}

	step := 1
	if from > to {
		step = -1
	}

	res := ""
	
	for i := from; i != to; i += step {
		res += formatTwoDigit(i) + ", "
	}
	res += formatTwoDigit(to) + "\n"
	return res
}

func formatTwoDigit(n int) string {
	if n < 10 {
		return "0" + string('0'+n)
	}
	return string('0'+n/10) + string('0'+n%10)
}

func main() {
	fmt.Print(FromTo(1, 10))
	fmt.Print(FromTo(10, 1))
	fmt.Print(FromTo(10, 10))
	fmt.Print(FromTo(100, 10))
}
