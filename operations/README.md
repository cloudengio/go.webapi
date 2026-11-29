# Package [cloudeng.io/webapi/operations](https://pkg.go.dev/cloudeng.io/webapi/operations?tab=doc)

```go
import cloudeng.io/webapi/operations
```

Package operations provides support for invoking various operations on web
APIs.

## Variables
### ErrResponseTooLarge
```go
ErrResponseTooLarge = errors.New("response body too large")

```
ErrResponseTooLarge is wrapped by the error returned for a response whose
body exceeds the limit set by WithMaxResponseBytes.



## Functions
### Func RunCrawl
```go
func RunCrawl[ScanT, EndpointT any](ctx context.Context, crawler *Crawler[ScanT, EndpointT], handler CrawlHandler[EndpointT]) error
```
RunCrawl is a convenience function that runs a crawler and calls the
supplied handler for each Object crawled.



## Types
### Type Auth
```go
type Auth interface {
	// WithAuthorization adds an authorization header or other required
	// authorization information to the provided http.Request.
	WithAuthorization(context.Context, *http.Request) error
}
```
Auth represents an authorization mechanism.


### Type CrawlHandler
```go
type CrawlHandler[EndpointT any] func(context.Context, []content.Object[EndpointT, Response]) error
```


### Type Crawler
```go
type Crawler[ScanT any, EndpointT any] struct {
	// contains filtered or unexported fields
}
```
Crawler is a generic crawler that can be used to iterate over a paginated
API endpoint (using a Scanner) that enumerates objects that can be
downloaded using a Fetcher. The Fetcher is responsible for decoding the
results of each response from the paginated API and downloading the objects.

### Functions

```go
func NewCrawler[ScanT, EndpointT any](scanner *Scanner[ScanT], fetcher Fetcher[ScanT, EndpointT]) *Crawler[ScanT, EndpointT]
```
NewCrawler creates a new crawler that scans the API using the provided
Scanner with the result of each scan being passed to the Fetcher to download
each item returned by the scan.



### Methods

```go
func (c *Crawler[ScanT, EndpointT]) Run(ctx context.Context, ch chan<- []content.Object[EndpointT, Response]) error
```
Run runs the crawler. It consists of a scan loop that calls a Fetcher for
each scan response.




### Type Decodable
```go
type Decodable interface {
	json.UnmarshalerFrom
}
```
Decodable specifies the constraint for types that can unmarshal themselves
from a jsontext.Decoder, matching the json.UnmarshalerFrom interface in
encoding/json/v2.


### Type Encoding
```go
type Encoding int
```
Encoding represents the encoding scheme used for the response body.

### Constants
### JSONEncoding
```go
const JSONEncoding Encoding = iota
```



### Methods

```go
func (e Encoding) ContentType() string
```
ContentType returns the content type associated with this encoding.




### Type Endpoint
```go
type Endpoint[T any] struct {
	// contains filtered or unexported fields
}
```
Endpoint represents an API endpoint that can be invoked using GET.
The response body is unmarshaled into the specified type T. Use PutEndpoint
for operations where both the request and response bodies can be typed.

### Functions

```go
func NewEndpoint[T any](opts ...Option) *Endpoint[T]
```
NewEndpoint returns a new endpoint for the specified type.


```go
func NewStream(opts ...Option) *Endpoint[any]
```
NewStream returns a new endpoint for streaming responses without requiring a
type parameter.



### Methods

```go
func (ep *Endpoint[T]) Get(ctx context.Context, url string) (T, []byte, Encoding, error)
```
Get invokes a GET request on this endpoint (without a body).


```go
func (ep *Endpoint[T]) IssueRequest(ctx context.Context, req *http.Request) (T, []byte, Encoding, *http.Response, error)
```
IssueRequest invokes an arbitrary request on this endpoint using the
supplied http.Request. The Body in the http.Response has already been read
and its contents returned as the second return value.


```go
func (ep *Endpoint[T]) IssueStream(ctx context.Context, req *http.Request) (*http.Response, error)
```
IssueStream is like IssueRequest except that it returns as soon as the
response headers have been received, with the Body in the http.Response
unread, for responses that are streamed. The caller must close the Body.
A response that is not a success is read, up to a limit, and closed as for
IssueRequest, and is returned with its error.

The request is made with ctx, which also governs the Body: cancelling
it ends the stream. Only establishing the stream is rate controlled and
retried; the rate controller's backoff does not apply to a stream that has
been established and then ends, so a caller that re-establishes it in a
loop should delay between attempts. The http.Client, see WithHTTPClient,
must not have a Timeout since that includes the time spent reading the Body.
The type parameter of the Endpoint is not used.




### Type Error
```go
type Error struct {
	Err        error
	Status     string
	StatusCode int
	Attempts   int
}
```
Error is returned for a request that fails, either because of an error, Err,
or because of an unsuccessful response, StatusCode.

### Methods

```go
func (err *Error) Error() string
```


```go
func (err *Error) Unwrap() error
```
Unwrap returns Err.




### Type FS
```go
type FS interface {
	content.FS
	filewalk.FS
}
```
FS defines a filesystem interface to be broadly used by webapi packages and
clients. It is defined in operations for convenience.


### Type Fetcher
```go
type Fetcher[ScanT, EndpointT any] interface {
	Fetch(context.Context, ScanT, chan<- []content.Object[EndpointT, Response]) error
}
```
Fetcher is a generic interface for fetching objects from an API endpoint as
part of a crawl. The Fetcher extracts/decodes items to be fetched from the
result of a Scan and then downloads each item.


### Type Marshal
```go
type Marshal func(any) ([]byte, error)
```
Marshal represents a function that can be used to marshal a request body.


### Type Option
```go
type Option func(o *options)
```
Option represents an option that can be used when creating new Endpoints and
Streams.

### Functions

```go
func WithAuth(a Auth) Option
```
WithAuth specifies the instance of Auth to use when making requests.


```go
func WithHTTPClient(client *http.Client) Option
```
WithHTTPClient specifies the http.Client to use for making requests.
If not specified, http.DefaultClient is used.


```go
func WithJSONTextOptions(opts ...jsontext.Options) Option
```
WithJSONTextOptions specifies options to configure the jsontext.Decoder used
by streaming operations.


```go
func WithLogger(logger *slog.Logger) Option
```
WithLogger specifies the logger to use for logging request and response
information. If not specified, no logging is performed.


```go
func WithMarshal(marshal Marshal, e Encoding) Option
```
WithMarshal specifies a custom marshaling function to use for encoding
request bodies. The default is json.Marshal.


```go
func WithMaxResponseBytes(n int64) Option
```
WithMaxResponseBytes limits the size of the body of a successful response
that is read and unmarshaled, ie. by Get, Put, Post and IssueRequest;
larger responses result in an *Error that wraps ErrResponseTooLarge, without
the body being read in full. The body of an unsuccessful response is always
limited to 64KiB. It does not apply to the Body returned by IssueStream,
which is read by the caller, or to a Stream. There is no limit if n is zero
or negative, which is the default.


```go
func WithNoRetries() Option
```
WithNoRetries disables all retries: a request is issued at most once and any
network error, or response with one of the backoff status codes configured
via WithRateController, is returned immediately as an *Error, regardless of
the rate controller's backoff. Rate limiting, ie. waiting before the request
is issued, still applies. Use it for requests that are not idempotent,
such as those that create orders or make payments, where a request that
timed out may still have been processed by the server and retrying it could
repeat the operation.


```go
func WithRateController(rc *ratecontrol.Controller, statusCodes ...int) Option
```
WithRateController sets the rate controller to use to enforce rate control
and backoff. Requests that fail with a retryable network error, or with one
of statusCodes, are retried according to the rate controller's backoff
algorithm, eg. ratecontrol.WithExponentialBackoff. If no backoff algorithm
is configured, which is the default, such requests are not retried and the
failure is returned immediately.


```go
func WithSigner(signer Signer) Option
```
WithSigner specifies a Signer function to use for signing requests.


```go
func WithSuccessCodes(codes ...int) Option
```
WithSuccessCodes specifies the HTTP status codes that should be considered
successful responses. If not specified, only http.StatusOK (200) is
considered a successful response for Get operations and http.StatusOK (200)
http.StatusAccepted or for Put/Post operations.


```go
func WithUnmarshal(u Unmarshal, e Encoding) Option
```
WithUnmarshal specifies a custom unmarshaling function to use for decoding
response bodies. The default is json.Unmarshal.




### Type Paginator
```go
type Paginator[T any] interface {
	// Next is called with the returned type and response for that operation.
	// The first URL to use in a scan is generated by calling Next with an empty
	// payload and nil *http.Response
	Next(ctx context.Context, t T, r *http.Response) (req *http.Request, done bool, err error)
}
```
Paginator represents the ability to generate the next request (URL with
optional body) given the response from the previous request. Paginators are
typically used with Scanners to iterate over a paginated API.


### Type PutEndpoint
```go
type PutEndpoint[RequestT, ResponseT any] struct {
	// contains filtered or unexported fields
}
```
PutEndpoint represents an API endpoint that supports PUT requests with a
request body of type RequestT and a response body of type ResponseT.

### Functions

```go
func NewPutEndpoint[RequestT, ResponseT any](opts ...Option) *PutEndpoint[RequestT, ResponseT]
```



### Methods

```go
func (ep *PutEndpoint[RequestT, ResponseT]) IssueRequest(ctx context.Context, req *http.Request, data RequestT) (ResponseT, []byte, Encoding, *http.Response, error)
```
IssueRequest invokes an arbitrary request on this endpoint using the
supplied http.Request except that the Request body is overridden with
encoding of the supplied data.


```go
func (ep *PutEndpoint[RequestT, ResponseT]) Post(ctx context.Context, url string, data RequestT) (ResponseT, []byte, Encoding, error)
```
Post invokes a POST request on this endpoint with a request of type RequestT
and a response of type ResponseT.


```go
func (ep *PutEndpoint[RequestT, ResponseT]) Put(ctx context.Context, url string, data RequestT) (ResponseT, []byte, Encoding, error)
```
Put invokes a PUT request on this endpoint with a request of type RequestT
and a response of type ResponseT.




### Type Response
```go
type Response struct {
	// The raw bytes of the response.
	Bytes []byte
	// The encoding used for Bytes.
	Encoding Encoding
	// When the response was received.
	When time.Time

	// Fields copied from the http.Response.
	Headers                http.Header
	Trailers               http.Header
	ContentLength          int64
	StatusCode             int
	ProtoMajor, ProtoMinir int
	TransferEncoding       []string

	// Any error encountered during the operation.
	Error error

	// Checkpoint is an opaque value that can be used to resume an
	// operation at a later time. This is used generally used by implementations
	// of Crawler/Fetcher.
	Checkpoint []byte

	// Current and Total, if non-zero, provide an indication of progress.
	Current int64
	Total   int64
}
```
Response contains metadata for the result of an operation and is used for
the response field of the content.Object returned by the Fetcher.

### Methods

```go
func (r *Response) FromHTTPResponse(hr *http.Response)
```




### Type Scanner
```go
type Scanner[T any] struct {
	// contains filtered or unexported fields
}
```
Scanner provides the ability to iterate over a paginated API a page at a
time. The next page is fetched whilst the current one is being processed.

### Functions

```go
func NewScanner[T any](paginator Paginator[T], opts ...Option) *Scanner[T]
```
NewScanner creates a new Scanner using the supplied paginator. The options
are used to create the underlying Endpoint. Close must be called if the
Scanner is not used until Scan returns false.



### Methods

```go
func (sc *Scanner[T]) Body() []byte
```
Body returns the body for the current page.


```go
func (sc *Scanner[T]) Close() error
```
Close stops any fetching of pages that is in progress. It is only required
if Scan has not returned false, and may be called more than once.


```go
func (sc *Scanner[T]) Err() error
```
Err returns the first error encountered during scanning.


```go
func (sc *Scanner[T]) ErrDetail() ([]byte, *http.Request, error)
```
ErrDetail returns the first error encountered during scanning along with
the body and request that caused the error. This can be used to provide more
context when debugging errors. The body and request will never be nil, but
may be empty if the error occurred before a request was made or a response
was received.

The placeholder request is allocated per call rather than shared between
Scanners: http.Request is mutable, so a single shared instance could be
modified by one caller for every other. ErrDetail is called at most once per
scan, so the allocation is immaterial next to the requests the scan issues.


```go
func (sc *Scanner[T]) HTTPResponse() *http.Response
```
HTTPResponse returns the response for the current page.


```go
func (sc *Scanner[T]) Response() T
```
Response returns the response for the current page.


```go
func (sc *Scanner[T]) Scan(ctx context.Context) bool
```
Scan iterates over the paginated API. It returns true if there is another
page to scan, false otherwise. The pages being prefetched use ctx, so it
must remain valid for the duration of the scan.




### Type Signer
```go
type Signer func(ctx context.Context, header http.Header, payload []byte) error
```
Signer represents a function that can be used to sign requests, e.g.
by adding appropriate headers. This is used for operations that require
signing of requests. Signer is called with the payload to be signed and the
header to which signature information should be added.


### Type Stream
```go
type Stream[T Decodable] struct {
	// contains filtered or unexported fields
}
```
Stream wraps an active HTTP response stream and decodes items of type T.

### Methods

```go
func (s *Stream[T]) Close() error
```
Close closes the underlying HTTP response body.


```go
func (s *Stream[T]) Decoder() *jsontext.Decoder
```
Decoder returns the underlying *jsontext.Decoder.


```go
func (s *Stream[T]) Next(val T) error
```
Next reads and unmarshals the next item from the stream into val. It returns
io.EOF when the stream terminates cleanly.


```go
func (s *Stream[T]) Response() *http.Response
```
Response returns the underlying *http.Response.




### Type StreamEndpoint
```go
type StreamEndpoint[T Decodable] struct {
	// contains filtered or unexported fields
}
```
StreamEndpoint represents an API endpoint that produces a continuous stream
of unmarshaled instances of type T.

### Functions

```go
func NewStreamEndpoint[T Decodable](opts ...Option) *StreamEndpoint[T]
```
NewStreamEndpoint returns a new StreamEndpoint for the specified Decodable
type.



### Methods

```go
func (ep *StreamEndpoint[T]) Get(ctx context.Context, url string) (*Stream[T], error)
```
Get invokes a GET request on url and returns a typed Stream.


```go
func (ep *StreamEndpoint[T]) IssueStream(ctx context.Context, req *http.Request) (*Stream[T], error)
```
IssueStream issues req and, on success, returns a typed Stream.




### Type Unmarshal
```go
type Unmarshal func([]byte, any) error
```
Unmarshal represents a function that can be used to unmarshal a response
body.




## Examples
### [ExampleStreamEndpoint_singleType](https://pkg.go.dev/cloudeng.io/webapi/operations?tab=doc#example-StreamEndpoint_singleType)
ExampleStreamEndpoint_singleType demonstrates reading a stream of
homogeneous items.

### [ExampleStreamEndpoint_unionType](https://pkg.go.dev/cloudeng.io/webapi/operations?tab=doc#example-StreamEndpoint_unionType)
ExampleStreamEndpoint_unionType demonstrates reading a stream of
heterogeneous items using a tagged union / envelope type.




