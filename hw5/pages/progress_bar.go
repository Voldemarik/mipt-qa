package pages

import (
	"hw5/config"
	"strconv"

	"github.com/mxschmitt/playwright-go"
)

type ProgressBarPage struct {
	page        playwright.Page
	startButton playwright.Locator
	stopButton  playwright.Locator
	progressBar playwright.Locator
}

func NewProgressBarPage(page playwright.Page) *ProgressBarPage {
	return &ProgressBarPage{
		page:        page,
		startButton: page.Locator("#startButton"),
		stopButton:  page.Locator("#stopButton"),
		progressBar: page.Locator("#progressBar"),
	}
}

func (p *ProgressBarPage) Open() error {
	_, err := p.page.Goto(config.BaseURL + "/progressbar")
	return err
}

func (p *ProgressBarPage) Start() error {
	return p.startButton.Click()
}

func (p *ProgressBarPage) Stop() error {
	return p.stopButton.Click()
}

func (p *ProgressBarPage) GetProgress() (int, error) {
	value, err := p.progressBar.GetAttribute("aria-valuenow")
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(value)
}

func (p *ProgressBarPage) WaitForProgress(target int) error {
	_, err := p.page.WaitForFunction(
		`target => {
			const bar = document.querySelector("#progressBar");
			return bar && Number(bar.getAttribute("aria-valuenow")) >= target;
		}`,
		target,
		playwright.PageWaitForFunctionOptions{
			Timeout: playwright.Float(60000),
		},
	)

	return err
}
