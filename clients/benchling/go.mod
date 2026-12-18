module cloudeng.io/webapi/clients/benchling

go 1.27.0

require (
	cloudeng.io/algo v0.0.0-20261217172529-15308d7c549f
	cloudeng.io/errors v0.0.14-0.20261211200254-402a023bdfa8
	cloudeng.io/file v0.0.0-20261217172529-15308d7c549f
	cloudeng.io/logging v0.0.0-20261217172529-15308d7c549f
	cloudeng.io/path v0.0.10-0.20261211200254-402a023bdfa8
	cloudeng.io/sync v0.0.14-0.20261211200254-402a023bdfa8
	cloudeng.io/webapi/operations v0.0.0-20261129014204-4abe07aa1882
	github.com/labstack/echo/v5 v5.5.0
	github.com/oapi-codegen/runtime v1.10.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	cloudeng.io/cmdutil v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/net v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/os v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/text v0.0.16-0.20261211200254-402a023bdfa8 // indirect
	github.com/apapsch/go-jsonmerge/v2 v2.0.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)

replace cloudeng.io/webapi/operations => ../../operations
