package cmd

import (
	"fmt"
	"html/template"
	"os"
	gosync "sync"
	"time"

	"github.com/pkg/browser"
)

const loginPageLifetime = time.Minute

var openBrowserFile = browser.OpenFile

var loginRedirectPage = template.Must(template.New("login").Parse(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta http-equiv="refresh" content="0;url={{.}}">
<title>CloudQuery login</title>
</head>
<body><a href="{{.}}">Continue to the CloudQuery login</a></body>
</html>
`))

type loginPage struct {
	path   string
	remove func()
}

func openLoginPage(loginURL string) (*loginPage, error) {
	file, err := os.CreateTemp("", "cloudquery-login-*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to create the login page: %w", err)
	}
	page := newLoginPage(file.Name())

	if err := loginRedirectPage.Execute(file, loginURL); err != nil {
		_ = file.Close()
		page.remove()
		return nil, fmt.Errorf("failed to write the login page: %w", err)
	}
	if err := file.Close(); err != nil {
		page.remove()
		return nil, fmt.Errorf("failed to write the login page: %w", err)
	}
	if err := openBrowserFile(page.path); err != nil {
		page.remove()
		return nil, err
	}
	time.AfterFunc(loginPageLifetime, page.remove)
	return page, nil
}

func newLoginPage(path string) *loginPage {
	var once gosync.Once
	return &loginPage{
		path: path,
		remove: func() {
			once.Do(func() { _ = os.Remove(path) })
		},
	}
}
