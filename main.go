package main

import "fmt"

func main() {
	ch := make(chan string, 3)
	ch <- "Привет"
	ch <- "Мир"
	ch <- "golang"

	// ch <- "Четвертое сообщение"

	// выдали такую ошибку
	// fatal error: all goroutines are asleep - deadlock!

	// goroutine 1 [chan send]:
	// main.main()
	//         /home/amanjol/projects/channels/main.go:11 +0x69
	// exit status 2

	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)

}

// func checkChannel(ch chan string) {
// 	val, ok := <-ch
// 	if ok {
// 		fmt.Println(val)
// 	} else {
// 		fmt.Println("Канал закрыт!")
// 	}
// }

// func main() {
// 	openedCh := make(chan string)
// 	go func() {
// 		openedCh <- "Привет"
// 	}()

// 	checkChannel(openedCh)

// 	closedCh := make(chan string)
// 	close(closedCh)

// 	checkChannel(closedCh)

// }

// func filterEven(input chan int, output chan int) {
// 	for v := range input {
// 		if v%2 == 0 {
// 			output <- v
// 		}
// 	}
// 	close(output)
// }

// func main() {
// 	inputCh := make(chan int)
// 	outputCh := make(chan int, 10)

// 	go filterEven(inputCh, outputCh)

// 	for i := 1; i <= 10; i++ {
// 		inputCh <- i

// 	}
// 	close(inputCh)

// 	for v := range outputCh {
// 		fmt.Println(v)
// 	}
// }

// func sumReader(ch chan int) {
// 	sum := 0

// 	for v := range ch {
// 		sum += v
// 	}

// 	fmt.Println("Сумма:", sum)
// }

// func main() {
// 	var wg sync.WaitGroup
// 	intCh := make(chan int)
// 	wg.Add(1)
// 	go func() {
// 		defer wg.Done()
// 		sumReader(intCh)
// 	}()

// 	intCh <- 5
// 	intCh <- 10
// 	intCh <- 100
// 	close(intCh)

// 	wg.Wait()
// }

// func emitNumbers(ch chan int) {
// 	for i := 1; i <= 5; i++ {
// 		ch <- i
// 	}
// 	close(ch)
// }

// func main() {
// 	intCh := make(chan int)

// 	go emitNumbers(intCh)

// 	for v := range intCh {
// 		fmt.Println(v)
// 	}

// }

// func squareWorker(number int, ch chan int) {
// 	ch <- number * number
// }

// func main() {
// 	ch := make(chan int)

// 	go squareWorker(9, ch)

// 	msg := <-ch

// 	fmt.Println(msg)
// }

// func sendGreeting(ch chan string) {
// 	ch <- "Привет из горутины!"
// }

// func main() {
// 	ch := make(chan string)
// 	go sendGreeting(ch)

// 	msg := <-ch

// 	fmt.Println(msg)

// }
