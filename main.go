package main

import "fmt"

type Message struct {
	Content string
}

type User struct {
	Name string
}



var eventRegistry = map[string]func() any{
	"MESSAGE_CREATE": func() any {
		return &Message{} // or Message{} for a value
	},
	"USER_CREATE": func() any {
		return &User{}
	},
}

func createEvent(eventType string) (any, bool) {
	ctor, ok := eventRegistry[eventType]
	if !ok {
		return nil, false
	}
	return ctor(), true
}


func main() {
	raw, ok := createEvent("MESSAGE_CREATE")
	if !ok {
		fmt.Println("unknown event")
		return
	}

	msg := raw.(*Message)
	msg.Content = "Hello!"
	fmt.Printf("Created: %+v\n", msg)
}