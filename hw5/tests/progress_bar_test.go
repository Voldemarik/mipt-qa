package tests

import (
	"testing"
	"time"

	"hw5/pages"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
)

func TestProgressBar(t *testing.T) {
	runner.Run(t, "Progress Bar", func(t provider.T) {
		t.Title("Остановка прогресс-бара на 75%")
		t.Feature("Progress Bar")
		t.Description("Проверка начального значения, достижения 75% и остановки прогресс-бара")

		page := pages.NewProgressBarPage(setup(t))

		// Arrange
		if err := page.Open(); err != nil {
			t.Fatal(err)
		}

		initial, err := page.GetProgress()
		if err != nil {
			t.Fatal(err)
		}

		if initial != 25 {
			t.Fatalf("Expected initial progress 25, got %d", initial)
		}

		target := 75

		// Act
		if err := page.Start(); err != nil {
			t.Fatal(err)
		}

		if err := page.WaitForProgress(target); err != nil {
			t.Fatal(err)
		}

		if err := page.Stop(); err != nil {
			t.Fatal(err)
		}

		// Assert
		actual, err := page.GetProgress()
		if err != nil {
			t.Fatal(err)
		}

		if actual < target || actual > target+5 {
			t.Fatalf("Expected progress 75-80, got %d", actual)
		}

		time.Sleep(time.Second)

		stopped, err := page.GetProgress()
		if err != nil {
			t.Fatal(err)
		}

		if stopped != actual {
			t.Fatalf("Progress did not stop: %d -> %d", actual, stopped)
		}

		t.Logf("Target: %d%%, actual: %d%%", target, actual)
	})
}
