package backlog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (transport transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func mockResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{
		Status: http.StatusText(status), StatusCode: status,
		ContentLength: int64(len(body)),
		Header:        make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req,
	}
}

func TestIssueQuery(t *testing.T) {
	client, err := NewClient(Config{
		Host: "example.backlog.jp", APIKey: "key", AccessToken: "token", UserAgent: "example",
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v2/issues" {
				t.Fatalf("unexpected request %s %s", req.Method, req.URL)
			}
			if req.Header.Get("Backlog-API-Key") != "key" || req.Header.Get("Authorization") != "" ||
				req.Header.Get("User-Agent") != "example" {
				t.Fatal("unexpected authentication or user-agent headers")
			}
			want := url.Values{
				"projectId[]": {"12", "34"}, "customField_5[0]": {"9"},
				"customField_5[1]": {"8"}, "hasDueDate": {"false"},
			}
			if got := req.URL.Query(); !reflect.DeepEqual(got, want) {
				t.Fatalf("query = %v, want %v", got, want)
			}
			return mockResponse(req, 200, `[{"id":9007199254740993,"issueKey":"TEST-1"}]`), nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	issues, err := client.GetIssues(context.Background(), &GetIssuesParams{
		ProjectID: []int64{12, 34}, HasDueDate: Ptr(false),
		CustomFields: Params{"customField_5": []int{9, 8}},
	})
	if err != nil || len(issues) != 1 || issues[0].ID != 9007199254740993 {
		t.Fatalf("GetIssues = %v, %v", issues, err)
	}
}

func TestDocumentRequests(t *testing.T) {
	var calls int
	client, err := NewClient(Config{
		Host: "example.backlog.jp", AccessToken: "token",
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			calls++
			if got := req.Header.Get("Authorization"); got != "Bearer token" {
				t.Fatalf("authorization = %q", got)
			}
			const path = "/api/v2/documents/A%2FB"
			switch req.Method {
			case http.MethodPatch:
				if req.URL.EscapedPath() != path {
					t.Fatalf("path = %s", req.URL.EscapedPath())
				}
				if err := req.ParseForm(); err != nil {
					t.Fatal(err)
				}
				if want := (url.Values{"emoji": {""}}); !reflect.DeepEqual(req.PostForm, want) {
					t.Fatalf("form = %v, want %v", req.PostForm, want)
				}
				return mockResponse(req, 200, `{"id":"A/B","emoji":null}`), nil
			case http.MethodPost:
				if req.URL.EscapedPath() != path+"/attachments" {
					t.Fatalf("path = %s", req.URL.EscapedPath())
				}
				reader, err := req.MultipartReader()
				if err != nil {
					t.Fatal(err)
				}
				part, err := reader.NextPart()
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(part)
				if err != nil || string(body) != "file contents" ||
					part.FormName() != "file" || part.FileName() != "test.txt" {
					t.Fatalf("multipart part = %q %q %q, %v", part.FormName(), part.FileName(), body, err)
				}
				return mockResponse(req, 201, `{"id":42}`), nil
			case http.MethodGet:
				if req.URL.EscapedPath() != path+"/attachments/42" {
					t.Fatalf("path = %s", req.URL.EscapedPath())
				}
				resp := mockResponse(req, 200, "file contents")
				resp.Header.Set("Content-Type", "text/plain")
				resp.Header.Set("Content-Disposition", "attachment; filename=fallback.txt; filename*=UTF-8''%E6%97%A5.txt")
				return resp, nil
			default:
				t.Fatalf("unexpected method %s", req.Method)
				return nil, nil
			}
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := client.GetDocument(ctx, ".."); err == nil {
		t.Fatal("accepted a dot segment")
	}
	if _, err := client.UpdateDocument(ctx, "A/B", UpdateDocumentParams{}); err == nil {
		t.Fatal("accepted an empty document update")
	}
	doc, err := client.UpdateDocument(ctx, "A/B", UpdateDocumentParams{Emoji: Ptr("")})
	if err != nil || doc.ID != "A/B" || doc.Emoji != nil {
		t.Fatalf("UpdateDocument = %+v, %v", doc, err)
	}
	upload, err := NewFileUpload("test.txt", strings.NewReader("file contents"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := client.AddDocumentAttachment(ctx, "A/B", upload)
	if err != nil || info.ID != 42 {
		t.Fatalf("AddDocumentAttachment = %+v, %v", info, err)
	}
	file, err := client.DownloadDocumentAttachment(ctx, "A/B", 42)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Body.Close()
	body, err := io.ReadAll(file.Body)
	if err != nil || string(body) != "file contents" || file.Filename != "日.txt" || file.ContentType != "text/plain" {
		t.Fatalf("download = %+v %q, %v", file, body, err)
	}
	if calls != 3 {
		t.Fatalf("requests = %d, want 3", calls)
	}
}

func TestOAuth2AndAPIErrors(t *testing.T) {
	config := Config{Host: "example.backlog.jp", APIKey: "key"}
	config.HTTPClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/api/v2/space" {
			return mockResponse(req, 401, `{"errors":[{"message":"Invalid key","code":11}]}`), nil
		}
		if req.Method != http.MethodPost || req.URL.Path != "/api/v2/oauth2/token" ||
			req.Header.Get("Backlog-API-Key") != "" {
			t.Fatalf("unexpected token request %s %s", req.Method, req.URL)
		}
		if err := req.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if req.PostForm.Get("client_id") != "client" || req.PostForm.Get("client_secret") != "secret" {
			t.Fatal("missing OAuth credentials")
		}
		switch req.PostForm.Get("grant_type") {
		case "authorization_code":
			if req.PostForm.Get("code") != "code" || req.PostForm.Get("redirect_uri") != "https://example.com/?a=b&c=d" {
				t.Fatal("incorrect authorization code exchange")
			}
		case "refresh_token":
			if req.PostForm.Get("refresh_token") != "refresh" {
				t.Fatal("incorrect refresh token exchange")
			}
		default:
			t.Fatal("unexpected grant type")
		}
		return mockResponse(req, 200, `{"access_token":"access","expires_in":3600}`), nil
	})}
	client, err := NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = client.GetSpace(ctx)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 || len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != 11 {
		t.Fatalf("unexpected API error %v", err)
	}
	oauth, err := NewOAuth2(config, OAuth2Credentials{ClientID: "client", ClientSecret: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	const redirect = "https://example.com/?a=b&c=d"
	authURL, err := url.Parse(oauth.GetAuthorizationURL(redirect, "+/="))
	if err != nil {
		t.Fatal(err)
	}
	if authURL.Path != "/OAuth2AccessRequest.action" || authURL.Query().Get("redirect_uri") != redirect ||
		authURL.Query().Get("state") != "+/=" || authURL.Query().Get("response_type") != "code" {
		t.Fatalf("unexpected authorization URL %s", authURL)
	}
	token, err := oauth.GetAccessToken(ctx, "code", redirect)
	if err != nil || token.AccessToken != "access" || token.ExpiresIn != 3600 {
		t.Fatalf("GetAccessToken = %+v, %v", token, err)
	}
	token, err = oauth.RefreshAccessToken(ctx, "refresh")
	if err != nil || token.AccessToken != "access" {
		t.Fatalf("RefreshAccessToken = %+v, %v", token, err)
	}
}
