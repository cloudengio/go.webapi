module cloudeng.io/webapi/clients/schwab

go 1.27.0

require (
	cloudeng.io/algo v0.0.0-20261128182720-0bd27e24c402
	cloudeng.io/file v0.0.0-20261128024402-46910e85ea6d
	cloudeng.io/sync v0.0.12-0.20261112002641-3f0b5fb85a24
	cloudeng.io/webapi/operations v0.0.0-20261129012350-73d3e80d902e
)

require (
	cloudeng.io/errors v0.0.14-0.20260312171538-61fcde6ce278 // indirect
	cloudeng.io/logging v0.0.0-20261128024402-46910e85ea6d // indirect
)

replace cloudeng.io/webapi/operations => ../../operations
