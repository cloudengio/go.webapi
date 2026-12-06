module cloudeng.io/webapi/clients/nws

go 1.27.0

require (
	cloudeng.io/algo v0.0.0-20261206220630-b6fb455d4554
	cloudeng.io/datetime v0.0.0-20261206220630-b6fb455d4554
	cloudeng.io/webapi/operations v0.0.0-20261129014204-4abe07aa1882
	cloudeng.io/webapi/webapitestutil v0.0.0-20260512044422-94ea35672b76
)

require (
	cloudeng.io/errors v0.0.14-0.20260312171538-61fcde6ce278 // indirect
	cloudeng.io/file v0.0.0-20261206220630-b6fb455d4554 // indirect
	cloudeng.io/logging v0.0.0-20261206220630-b6fb455d4554 // indirect
	cloudeng.io/net v0.0.0-20261206220630-b6fb455d4554 // indirect
	cloudeng.io/sync v0.0.12-0.20261112002641-3f0b5fb85a24 // indirect
)

replace cloudeng.io/webapi/operations => ../../operations

replace cloudeng.io/webapi/webapitestutil => ../../webapitestutil
