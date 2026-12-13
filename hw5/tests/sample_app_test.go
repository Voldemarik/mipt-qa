package tests

import (
	"testing"

	"hw5/pages"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
)

func TestSampleApp(t *testing.T) {
	runner.Run(t, "Sample App", func(t provider.T) {
		t.Title("Проверка авторизации и выхода")
		t.Feature("Sample App")
		t.Description("Проверка неправильного пароля, успешной авторизации и выхода из аккаунта")

		// Arrange
		page := pages.NewSampleAppPage(setup(t))

		if err := page.Open(); err != nil {
			t.Fatal(err)
		}

		username := "QAUser"

		checkStatus := func(expected string) {
			t.Helper()

			actual, err := page.GetStatus()
			if err != nil {
				t.Fatal(err)
			}

			if actual != expected {
				t.Fatalf("Expected %q, got %q", expected, actual)
			}

			t.Log(actual)
		}

		// Act
		if err := page.Login(username, "wrong"); err != nil {
			t.Fatal(err)
		}

		// Assert
		checkStatus("Invalid username/password")

		// Act
		if err := page.Login(username, "pwd"); err != nil {
			t.Fatal(err)
		}

		// Assert
		checkStatus("Welcome, " + username + "!")

		buttonText, err := page.GetButtonText()
		if err != nil {
			t.Fatal(err)
		}

		if buttonText != "Log Out" {
			t.Fatalf("Expected Log Out, got %q", buttonText)
		}

		// Act
		if err := page.Logout(); err != nil {
			t.Fatal(err)
		}

		// Assert
		checkStatus("User logged out.")
	})
}
