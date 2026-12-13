
.PHONY: test report open

test:
	rm -rf allure-results
	ALLURE_OUTPUT_PATH="$(CURDIR)" ALLURE_OUTPUT_FOLDER=allure-results go test -v -count=1 ./...

report:
	allure generate allure-results --clean -o allure-report

open:
	allure open allure-report
