package module1

import "fmt"

// In Go, embedding allows you to include one struct or interface inside another. The embedded type’s methods and fields get promoted, meaning they’re accessible directly from the outer struct.

// ✅ Example: Struct Embedding

type Logger struct{}

func (l Logger) Log(msg string) {
	fmt.Println("LOG:", msg)
}

type Service struct {
	Logger // embedded
	Name   string
}

/* func main() {
	s := Service{Name: "AuthService"}
	s.Log("Starting service...") // Logger's method is promoted
} */

// Output: LOG: Starting service...

// No need for s.Logger.Log() — Log() is promoted
