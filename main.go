package main

import "fmt"

func main() {
	fmt.Println("=== Semaphore: ограничение параллелизма до 3 ===")
	Semaphore()

	fmt.Println()
	fmt.Println("=== Semaphore2: то же на голом канале, лимит 2 ===")
	Semaphore2()
}
