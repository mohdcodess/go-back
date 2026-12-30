// Every Go file starts with a package name.
// "package main" is special: it tells Go to build a program you can run,
// not a library for other code to use.
package main

// import brings in code from other packages.
// "fmt" (short for "format") has functions for formatting and printing text.
import (
	"fmt"
)

// main is where the program starts. Go calls it automatically.
// A package can have only one main function, so each topic below has
// its own function, and main calls them in order.
func main() {
	// Println prints text to the terminal, then moves to a new line.
	fmt.Println("Hello, gitforgits.com")

	variables()
	controlStructures()
	arraysSlicesMaps()
	functions()
	concurrency()
}

// ---------- 1. Variables and types ----------

func variables() {
	fmt.Println("\n--- Variables ---")

	// Go is statically typed: every variable has a fixed type.
	// Long form: var <name> <type> = <value>
	var name string = "gitforgits.com"
	var visitors int = 1000
	fmt.Println(name, visitors)

	// Short form: := creates a variable and works out its type from the value.
	// It only works inside functions.
	site := "gitforgits.com" // Go infers string
	count := 1000            // Go infers int
	fmt.Println(site, count)

	// Go won't compile if you create a local variable and never use it.
	// That's why the variables above are printed.
}

// ---------- 2. Control structures ----------

func controlStructures() {
	fmt.Println("\n--- Control structures ---")

	visitors := 1000

	// if / else: no parentheses around the condition, but braces are required.
	// 1000 is not greater than 1000, so this prints "Normal traffic".
	// "else" must be on the same line as the closing brace.
	if visitors > 1000 {
		fmt.Println("High traffic")
	} else {
		fmt.Println("Normal traffic")
	}

	// for has three parts: start; condition; step.
	// i goes from 0 to 9, so the loop runs 10 times.
	// for is Go's only loop keyword; there is no "while".
	for i := 0; i < 10; i++ {
		fmt.Println("Visitor number", i+1)
	}

	// switch compares one value against several cases.
	// "day := 4;" creates day, which exists only inside this switch.
	// Go stops after the matching case, so you don't need "break".
	switch day := 4; day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday") // day is 4, so this one runs
	default:
		fmt.Println("Another day") // runs when no case matches
	}
}

// ---------- 3. Arrays, slices and maps ----------

func arraysSlicesMaps() {
	fmt.Println("\n--- Arrays, slices and maps ---")

	// Array: the size is fixed and can't change.
	// Without starting values, every element is 0.
	var scores [10]int
	scores[0] = 95 // positions start at 0
	fmt.Println("Array:", scores)

	// Slice: like an array, but it can grow. The brackets are empty.
	visitors := []int{250, 320, 280, 300}

	// append returns the updated slice, so store the result.
	visitors = append(visitors, 350)
	fmt.Println("Slice:", visitors, "length:", len(visitors))

	// Map: stores key-value pairs. Here keys are strings and values are ints.
	visitorCounts := map[string]int{"Monday": 300, "Tuesday": 450}
	visitorCounts["Wednesday"] = 500 // add a new key
	fmt.Println("Map:", visitorCounts)
	fmt.Println("Monday:", visitorCounts["Monday"]) // look up one value
}

// ---------- 4. Functions ----------

// greet takes a string called name and returns a string.
// Form: func <name>(<parameter> <type>) <return type>
func greet(name string) string {
	return "Hello, " + name // + joins strings
}

func functions() {
	fmt.Println("\n--- Functions ---")

	message := greet("gitforgits.com visitors")
	fmt.Println(message)
}

// ---------- 5. Concurrency: goroutines and channels ----------

// report does some work, then signals that it has finished.
// "chan bool" is a channel: a pipe that carries bool values between goroutines.
func report(done chan bool) {
	fmt.Println("Preparing report for gitforgits.com")
	done <- true // send a value into the channel
}

// process adds up the visitor numbers and sends the total into a channel.
// The book doesn't show this function, so this is a simple example of one.
func process(visitorData []int, result chan int) {
	total := 0

	// range goes through the slice one item at a time.
	// It gives the position and the value; _ ignores the position.
	for _, visitors := range visitorData {
		total += visitors
	}
	result <- total
}

func concurrency() {
	fmt.Println("\n--- Concurrency ---")

	// make creates the channel. The 1 means it can hold one value
	// before a sender has to wait.
	done := make(chan bool, 1)

	// "go" runs report in a goroutine (a lightweight thread),
	// so this function continues without waiting for it.
	go report(done)

	// Wait here until a value arrives from the channel.
	// Without this, the program could end before report finishes.
	<-done
	fmt.Println("Report finished")

	// Channels can carry data too, not just a "finished" signal.
	// A goroutine can't hand back a return value, so process sends
	// its answer through the result channel instead.
	visitorData := []int{250, 320, 280}
	result := make(chan int)
	go process(visitorData, result)

	total := <-result // wait for the answer and store it
	fmt.Println("Total visitors:", total)
}
