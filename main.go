// main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

func main() {
	// Define command-line flags
	addFlag := flag.String("add", "", "Add a new todo item")
	listFlag := flag.Bool("list", false, "List all todo items")
	completeFlag := flag.String("complete", "", "Mark todo by ID as complete")
	flag.Parse()

	var list TodoList
	fmt.Println(list)
	if err := list.Load(); err != nil {
		fmt.Printf("Error loading list: %v\n", err)
		os.Exit(1)
	}

	switch {
	case *addFlag != "":
		list.Add(*addFlag)
		if err := list.Save(); err != nil {
			fmt.Printf("Error saving list: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Added: %s\n", *addFlag)

	case *listFlag:
		fmt.Println("\n--- To-Do List ---")
		if len(list) == 0 {
			fmt.Println("No tasks yet! Use -add to create one.")
			return
		}
		for _, t := range list {
			status := "[ ]"
			if t.Completed {
				status = "[X]"
			}
			fmt.Printf("%s %d. %s (Created: %s)\n", status, t.ID, t.Title, t.CreatedAt.Format("2006-01-02"))
		}
		fmt.Println("------------------\n")

	case *completeFlag != "":
		id, err := strconv.Atoi(*completeFlag)
		if err != nil {
			fmt.Println("Error: Complete ID must be a number.")
			os.Exit(1)
		}
		if err := list.Complete(id); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err := list.Save(); err != nil {
			fmt.Printf("Error saving list: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Completed item ID: %d\n", id)

	default:
		flag.Usage()
	}
}
