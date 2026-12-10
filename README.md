# Backlog API client for Go

Go client for the 155 Backlog API operations exposed by the sibling
`backlog-js` implementation at commit `43d8ae8`. It also supports OAuth 2.0
authorization URLs, token exchange and token refresh.

```go
import backlog "github.com/takuji/backlog-api-client-go"

// Inside a function with a context.Context named ctx.
client, err := backlog.NewClient(backlog.Config{
    Host:   "your-space.backlog.jp",
    APIKey: apiKey,
})
if err != nil {
    return err
}

issues, err := client.GetIssues(ctx, &backlog.GetIssuesParams{
    ProjectID:  []int64{123},
    HasDueDate: backlog.Ptr(false),
})
if err != nil {
    return err
}
```

- Set either `APIKey` or `AccessToken`. Supply `Timeout` or an `HTTPClient` to
  customize the HTTP transport.
- Optional scalar parameters use pointers. Use `backlog.Ptr` to send an explicit
  zero, empty string, or false. Methods with optional parameter structs accept
  `nil`.
- For issue custom fields, set `CustomFields` with keys such as
  `customField_123`. Slice values are encoded as indexed parameters.
- Use `NewFileUpload` to send a file from an `io.Reader`. Close `FileData.Body`
  when a download is finished.
- Use `errors.As` with `*backlog.APIError` to inspect the HTTP status and Backlog
  error codes.
