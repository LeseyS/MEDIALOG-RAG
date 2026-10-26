package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/LeseyS/MEDIALOG-RAG/internal/app"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

const usage = "usage: admin add|reset|disable|enable -email someone@clinic.ru, or admin list"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}

	command := args[0]

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	address := flags.String("email", "", "user email")

	if err := flags.Parse(args[1:]); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if command != "list" && *address == "" {
		return errors.New(usage)
	}

	a, err := app.New(ctx)
	if err != nil {
		return fmt.Errorf("app.New: %w", err)
	}

	defer a.Close()

	err = execute(ctx, a.UseCase, command, *address)
	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("no account for %s", *address)
	}

	return err
}

func execute(ctx context.Context, uc *usecase.UseCase, command, email string) error {
	switch command {
	case "add":
		issued, err := uc.AddUser(ctx, email)
		if errors.Is(err, domain.ErrEmailTaken) {
			return fmt.Errorf("%s already has an account, use reset to issue a new password", email)
		}

		if err != nil {
			return fmt.Errorf("usecase.AddUser: %w", err)
		}

		fmt.Printf("account created\nemail:    %s\npassword: %s\nthe password is shown once, the user should change it after the first login\n", issued.Email, issued.Password)
	case "reset":
		issued, err := uc.ResetPassword(ctx, email)
		if err != nil {
			return fmt.Errorf("usecase.ResetPassword: %w", err)
		}

		fmt.Printf("password reset, sessions closed\nemail:    %s\npassword: %s\n", issued.Email, issued.Password)
	case "disable", "enable":
		if err := uc.SetUserDisabled(ctx, email, command == "disable"); err != nil {
			return fmt.Errorf("usecase.SetUserDisabled: %w", err)
		}

		fmt.Printf("%s: %sd\n", email, command)
	case "list":
		users, err := uc.ListUsers(ctx)
		if err != nil {
			return fmt.Errorf("usecase.ListUsers: %w", err)
		}

		return printUsers(users)
	default:
		return errors.New(usage)
	}

	return nil
}

func printUsers(users []dto.UserOut) error {
	var rows strings.Builder

	rows.WriteString("email\tstate\tcreated\n")

	for _, user := range users {
		state := "active"
		if user.Disabled {
			state = "disabled"
		}

		rows.WriteString(user.Email + "\t" + state + "\t" + user.CreatedAt.Format("2006-01-02 15:04") + "\n")
	}

	table := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	if _, err := table.Write([]byte(rows.String())); err != nil {
		return fmt.Errorf("write users: %w", err)
	}

	if err := table.Flush(); err != nil {
		return fmt.Errorf("print users: %w", err)
	}

	return nil
}
