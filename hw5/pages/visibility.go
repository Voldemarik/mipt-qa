package pages

import (
	"hw5/config"

	"github.com/mxschmitt/playwright-go"
)

type VisibilityPage struct {
	page       playwright.Page
	hideButton playwright.Locator
}

func NewVisibilityPage(page playwright.Page) *VisibilityPage {
	return &VisibilityPage{
		page:       page,
		hideButton: page.Locator("#hideButton"),
	}
}

func (p *VisibilityPage) Open() error {
	_, err := p.page.Goto(config.BaseURL + "/visibility")
	return err
}

func (p *VisibilityPage) HideButtons() error {
	return p.hideButton.Click()
}

func (p *VisibilityPage) IsButtonVisible(id string) (bool, error) {
	return p.page.Locator("#" + id).IsVisible()
}

func (p *VisibilityPage) ButtonCount(id string) (int, error) {
	return p.page.Locator("#" + id).Count()
}
