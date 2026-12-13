package tests

import (
	"testing"

	"hw5/pages"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
)

func TestVisibility(t *testing.T) {
	runner.Run(t, "Visibility", func(t provider.T) {
		t.Title("Проверка скрытия элементов")
		t.Feature("Visibility")
		t.Description("Проверка видимости кнопок до и после скрытия, а также удаления элемента из DOM")

		page := pages.NewVisibilityPage(setup(t))

		// Arrange
		if err := page.Open(); err != nil {
			t.Fatal(err)
		}

		buttons := []string{
			"removedButton",
			"zeroWidthButton",
			"invisibleButton",
		}

		for _, id := range buttons {
			visible, err := page.IsButtonVisible(id)
			if err != nil {
				t.Fatal(err)
			}

			if !visible {
				t.Fatalf("Button %s is initially hidden", id)
			}
		}

		// Act
		if err := page.HideButtons(); err != nil {
			t.Fatal(err)
		}

		// Assert
		for _, id := range buttons {
			visible, err := page.IsButtonVisible(id)
			if err != nil {
				t.Fatal(err)
			}

			if visible {
				t.Errorf("Button %s is still visible", id)
			}

			t.Logf("Button %s: visible=%t", id, visible)
		}

		count, err := page.ButtonCount("removedButton")
		if err != nil {
			t.Fatal(err)
		}

		if count != 0 {
			t.Error("Removed button still exists in DOM")
		}
	})
}
