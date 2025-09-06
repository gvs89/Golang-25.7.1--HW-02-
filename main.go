package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Print("Введите целое число: ") // ОШИБКА: осталось старое сообщение
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input := scanner.Text()
	fmt.Printf("Вы ввели число: %s\n", input) // ОШИБКА: осталось "число"
}



