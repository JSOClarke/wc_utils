package main

import (
	"fmt"
	"log"
	"os"
)

func digitLength(byte_number int) int {
	str := fmt.Sprintf("%d", byte_number)
	return len(str)
}

func printValues(new_lines, words, bytes int, text []byte) {

	fmt.Printf("%10d|", new_lines)
	fmt.Printf("%10d|", words)
	fmt.Printf("%10d|", bytes)
	fmt.Printf("%20s|\n", text)

}

func main() {

	if len(os.Args) < 1 {
		log.Fatalf("Not enough arguments passed")
	}
	// Requirements wc will count the lines, bytes of the file passed

	total_bytes := 0
	total_words := 0
	total_nl := 0
	var buff [1024]uint8
	for _, file_path := range os.Args[1:] {
		file, err := os.Open(file_path)
		if err != nil {
			log.Fatalf("Not able to open file")
		}
		defer file.Close()
		byte_counter := 0
		word_counter := 0
		nl_counter := 0
		inside_word := false
		for {

			b_read, err := file.Read(buff[:])
			if err != nil && err.Error() != "EOF" {
				log.Fatal("error: ", err.Error())
			}
			if b_read == 0 {

				if inside_word {
					word_counter += 1
				}

				printValues(nl_counter, word_counter, byte_counter, []byte(file_path))

				total_bytes += byte_counter
				total_words += word_counter
				total_nl += nl_counter

				break
			}
			byte_counter += count_bytes(buff[:b_read])
			counted_w, isInsideWord := count_words(buff[:b_read], inside_word)
			word_counter += counted_w
			inside_word = isInsideWord
			nl_counter += count_newlines(buff[:b_read])

		}
	}
	if len(os.Args) > 2 {
		printValues(total_nl, total_words, total_bytes, []byte("total"))
	}

}

func count_bytes(buffer []byte) int {
	return len(buffer)
}
func count_newlines(buffer []byte) int {
	count := 0
	for _, byteValue := range buffer {
		if byteValue == '\n' {
			count += 1
		}
	}
	return count
}

func count_words(buffer []byte, inside_word bool) (int, bool) {
	// fmt.Println("buffer values", buffer)
	w_count := 0
	// outside_word := false
	// a valid word is when there is a nonwhite space followed by a whitespace so we need to basically check if the current bv is a non-whitespace
	for _, byteValue := range buffer {
		if inside_word && (byteValue == ' ' || byteValue == '\n') {
			w_count += 1
			inside_word = false
		} else {
			if byteValue != ' ' && byteValue != '\n' {
				inside_word = true
			}
		}
	}
	return w_count, inside_word
}
