module cloudeng.io/webapi/clients/schwab

go 1.27.0

require (
	cloudeng.io/algo v0.0.0-20261128182720-0bd27e24c402
	cloudeng.io/file v0.0.0-20261123235553-076c9b54dc11
	cloudeng.io/sync v0.0.12-0.20260804222138-e9281ed260ba
	cloudeng.io/webapi/operations v0.0.0-20260510204434-243224b8f05a
)

require (
	cloudeng.io/errors v0.0.14-0.20260312171538-61fcde6ce278 // indirect
	cloudeng.io/logging v0.0.0-20261123235553-076c9b54dc11 // indirect
)

replace cloudeng.io/webapi/operations => ../../operations
