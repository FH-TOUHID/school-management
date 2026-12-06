package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
)

// Run once with ADMIN_INITIAL_PASSWORD supplied from a private environment variable.
// The script refuses to create a second admin account.
func main() {
	fmt.Fprintln(os.Stderr, "Legacy admin command disabled. Use SMS Authority web setup or dashboard.")
	os.Exit(1)
}

func legacyMain() {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	store, err := storage.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	service, err := auth.NewService(store)
	if err != nil {
		log.Fatal(err)
	}
	count, err := service.FindAdminCount()
	if err != nil {
		log.Fatal(err)
	}
	if count != 0 {
		log.Fatal("An admin already exists; refusing to create another")
	}
	password := os.Getenv("ADMIN_INITIAL_PASSWORD")
	if password == "" {
		log.Fatal("Set ADMIN_INITIAL_PASSWORD (see README); password is not accepted on the command line")
	}
	input := bufio.NewReader(os.Stdin)
	fmt.Print("Admin name: ")
	name, _ := input.ReadString('\n')
	fmt.Print("Admin login ID (email is fine): ")
	loginID, _ := input.ReadString('\n')
	user, err := service.CreateInitialAdmin(strings.TrimSpace(name), strings.TrimSpace(loginID), password)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Admin created: %s (%s). You can now log in.\n", user.Name, user.LoginID)
}
