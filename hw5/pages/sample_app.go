package pages

import (
	"hw5/config"

	"github.com/mxschmitt/playwright-go"
)

type SampleAppPage struct {
	page        playwright.Page
	username    playwright.Locator
	password    playwright.Locator
	loginButton playwright.Locator
	loginStatus playwright.Locator
}

func NewSampleAppPage(page playwright.Page) *SampleAppPage {
	return &SampleAppPage{
		page:        page,
		username:    page.Locator("input[name='UserName']"),
		password:    page.Locator("input[name='Password']"),
		loginButton: page.Locator("#login"),
		loginStatus: page.Locator("#loginstatus"),
	}
}

func (p *SampleAppPage) Open() error {
	_, err := p.page.Goto(config.BaseURL + "/sampleapp")
	return err
}

func (p *SampleAppPage) Login(username, password string) error {
	if err := p.username.Fill(username); err != nil {
		return err
	}

	if err := p.password.Fill(password); err != nil {
		return err
	}

	return p.loginButton.Click()
}

func (p *SampleAppPage) Logout() error {
	return p.loginButton.Click()
}

func (p *SampleAppPage) GetStatus() (string, error) {
	return p.loginStatus.InnerText()
}

func (p *SampleAppPage) GetButtonText() (string, error) {
	return p.loginButton.InnerText()
}
