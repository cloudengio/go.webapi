module cloudeng.io/webapi/clients/nws

go 1.27.0

require (
	cloudeng.io/algo v0.0.0-20261217172529-15308d7c549f
	cloudeng.io/datetime v0.0.0-20261217172529-15308d7c549f
	cloudeng.io/webapi/operations v0.0.0-20261129014204-4abe07aa1882
	cloudeng.io/webapi/webapitestutil v0.0.0-20260512044422-94ea35672b76
)

require (
	cloudeng.io/errors v0.0.14-0.20261211200254-402a023bdfa8 // indirect
	cloudeng.io/file v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/logging v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/net v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/os v0.0.0-20261217172529-15308d7c549f // indirect
	cloudeng.io/sync v0.0.14-0.20261211200254-402a023bdfa8 // indirect
	golang.org/x/sync v0.25.0 // indirect
)

replace cloudeng.io/webapi/operations => ../../operations

replace cloudeng.io/webapi/webapitestutil => ../../webapitestutil
