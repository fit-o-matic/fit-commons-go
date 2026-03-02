module github.com/fit-o-matic/fit-commons-go/examples/jira

go 1.25.4

require (
	github.com/fit-o-matic/fit-commons-go/httpc v0.0.0
	github.com/fit-o-matic/fit-commons-go/jira v0.0.0
	github.com/joho/godotenv v1.5.1
)

replace github.com/fit-o-matic/fit-commons-go/jira => ../../jira

replace github.com/fit-o-matic/fit-commons-go/httpc => ../../httpc
