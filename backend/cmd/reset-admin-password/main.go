// Offline recovery utility. Stop every process using the JSON store first.
package main

import (
	"bufio"
	"errors"
	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
)

func run(dir, addr, password string, in io.Reader, out io.Writer) error {
	if err := auth.ValidateNewPassword(password); err != nil {
		return fmt.Errorf("set ADMIN_NEW_PASSWORD: %w", err)
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("stop the backend first: %w", err)
	}
	defer l.Close()
	// Address guard is not a cross-process data lock.
	for _, name := range []string{"users.json", "sessions.json"} {
		info, err := os.Lstat(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file", name)
		}
	}
	store, err := storage.New(dir)
	if err != nil {
		return err
	}
	s := &auth.Service{Store: store}
	users, err := s.ListUsers()
	if err != nil {
		return err
	}
	var a auth.PublicUser
	count := 0
	for _, u := range users {
		if u.Role == "admin" {
			a = u
			count++
		}
	}
	if count != 1 || a.ID == "" {
		return errors.New("exactly one existing admin is required")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Data directory: %q\nCurrent Admin: %q (%q)\n", abs, a.Name, a.LoginID)
	fmt.Fprintln(out, "Stop ALL processes using this store and take a private backup first.")
	fmt.Fprint(out, "Confirm password reset (type yes): ")
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "yes" {
		return errors.New("cancelled; no changes made")
	}
	if err := s.ResetAdminPassword(a.ID, password); err != nil {
		return err
	}
	fmt.Fprintln(out, "Admin password reset successfully. Previous sessions invalidated. Account identity and school records preserved.")
	return nil
}
func main() {
	fmt.Fprintln(os.Stderr, "Legacy admin command disabled. Use SMS Authority web setup or dashboard.")
	os.Exit(1)
}

func legacyMain() {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}
	password := os.Getenv("ADMIN_NEW_PASSWORD")
	_ = os.Unsetenv("ADMIN_NEW_PASSWORD")
	if err := run(dir, addr, password, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
