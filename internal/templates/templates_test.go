//go:build unit

package templates_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/Linkimania/Me/internal/templates"
)

func TestNewTemplateStorage(t *testing.T) {
	cases := []struct {
		name    string
		dir     string
		isError bool
	}{
		{
			name:    "Bad Test",
			isError: true,
		},
		{
			name: "Good Test",
			dir:  "../../test/data",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := templates.NewTemplateStorage(c.dir)
			if c.isError {
				if err == nil {
					t.Fatalf("Need Error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist Error")
			}
			if res == nil {
				t.Fatalf("Res is nil")
			}
		})
	}
}

func TestRender(t *testing.T) {
	dir := "../../test/data"
	tmpl, err := templates.NewTemplateStorage(dir)
	if err != nil {
		t.Fatalf("Exist Error NewTemplate")
	}
	cases := []struct {
		name     string
		tmplName string
		isError  bool
	}{
		{
			name:    "Bad Test",
			isError: true,
		},
		{
			name:     "Good Test",
			tmplName: "sign.html",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tmpl.Render(context.Background(), w, c.tmplName, nil)
			if c.isError {
				if w.Code != http.StatusInternalServerError {
					t.Fatalf("Need Error")
				}
				return
			}
			if w.Code != http.StatusOK {
				t.Fatalf("Exist Error")
			}
		})
	}

}
