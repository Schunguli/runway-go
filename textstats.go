package main

import (
	"fmt"
	"os"
	"strings"
)

type report struct {
	characters int
	words      int
	sentences  int
	average    float64
	longest    string
	letters    [26]int
	grade      int
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <text-file>\n", os.Args[0])
		os.Exit(2)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read file: %v\n", err)
		os.Exit(1)
	}

	text := string(data)
	words := splitWords(text)

	result := report{
		characters: characterCount(text),
		words:      CountWords(text),
		sentences:  CountSentences(text),
		average:    averageWordLength(words),
		longest:    longestWord(words),
		letters:    letterFrequencies(text),
	}
	result.grade = readabilityGrade(
		CountLetters(text),
		result.words,
		result.sentences,
	)

	printReport(result)
}

func splitWords(text string) []string {
	words := []string{}
	start := -1

	for i := 0; i <= len(text); i++ {
		if i < len(text) && isASCIIwordByte(text[i]) {
			if start == -1 {
				start = i
			}
			continue
		}

		if start != -1 {
			words = append(words, text[start:i])
			start = -1
		}
	}

	return words
}

func characterCount(text string) int {
	return len(text)
}

func CountLetters(text string) int {
	count := 0
	for i := 0; i < len(text); i++ {
		if isASCIIletter(text[i]) {
			count++
		}
	}
	return count
}

func CountWords(text string) int {
	return len(splitWords(text))
}

func CountSentences(text string) int {
	count := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '.' || text[i] == '!' || text[i] == '?' {
			count++
		}
	}
	return count
}

func isASCIIwordByte(b byte) bool {
	return isASCIIletter(b) || (b >= '0' && b <= '9')
}

func isASCIIletter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func averageWordLength(words []string) float64 {
	if len(words) == 0 {
		return 0
	}

	total := 0
	for _, word := range words {
		total += len(word)
	}

	return float64(total) / float64(len(words))
}

func longestWord(words []string) string {
	longest := ""
	for _, word := range words {
		if len(word) > len(longest) {
			longest = word
		}
	}
	return longest
}

func letterFrequencies(text string) [26]int {
	var counts [26]int

	for i := 0; i < len(text); i++ {
		letter := text[i]
		if letter >= 'A' && letter <= 'Z' {
			letter += 'a' - 'A'
		}
		if letter >= 'a' && letter <= 'z' {
			counts[letter-'a']++
		}
	}

	return counts
}

func readabilityGrade(letters, words, sentences int) int {
	if words == 0 {
		return 0
	}

	L := float64(letters) * 100 / float64(words)
	S := float64(sentences) * 100 / float64(words)
	return int(0.0588*L - 0.296*S - 15.8 + 0.5)
}

func printReport(r report) {
	fmt.Printf(
		"Characters: %d\nWords: %d\nSentences: %d\nAverage word length: %.2f\nLongest word: %s\n",
		r.characters,
		r.words,
		r.sentences,
		r.average,
		displayEmpty(r.longest),
	)

	fmt.Println("Letter frequency:")
	for i, count := range r.letters {
		fmt.Printf("%c: %s\n", 'a'+i, strings.Repeat("*", count))
	}

	fmt.Printf("Readability grade: %d\n", r.grade)
}

func displayEmpty(value string) string {
	if value == "" {
		return "(none)"
	}
	return value
}