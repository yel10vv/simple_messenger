//go:build unit

package token_test

import (
	"context"
	"testing"

	"gitlab.com/Linkimania/Me/internal/token"
	"gitlab.com/Linkimania/Me/internal/utility"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		name    string
		key     []byte
		isError bool
		id      string
	}{
		{
			name:    "Good Test",
			key:     []byte("1"),
			isError: false,
			id:      "1",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			jwt := token.NewJwtToken(c.key, &utility.TimesProd{})
			got, err := jwt.Create(context.Background(), c.id)
			if c.isError {
				if err == nil {
					t.Fatal("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exiest Error")
			}

			if got == "" {
				t.Fatalf("Empty token")
			}
			if len(got) < 24 {
				t.Fatalf("Small token")
			}
		})
	}

}

func TestCheck(t *testing.T) {
	cases := []struct {
		name     string
		value    string
		key      []byte
		isError  bool
		idResp   string
		typeTime token.Times
	}{
		{
			name:   "Good Test",
			value:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJHZW5hIiwiZXhwIjoxNzM0NTM1MTc1N30.WHgy6OZUXf5lVKuqz4QiImGQIxqHbPaplkgGNXbCStE",
			key:    []byte("1"),
			idResp: "Gena",
		},
		{
			name:     "Time Except",
			value:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJHZW5hIiwiZXhwIjoxNzM0NTM1MTU3fQ.YWvtBi2dnSFOmAq7TN7TqDXtKdhVNIwDuK5gk_CvNEo",
			key:      []byte("1"),
			isError:  true,
			typeTime: &utility.TimesProd{},
		},
		{
			name:     "No Exp",
			value:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJHZW5hIn0.HbzsXvvK_Y96IY3OkhcR6SQMNlXuturns4Xqdwrc2V8",
			key:      []byte("1"),
			isError:  true,
			typeTime: &utility.TimesProd{},
		},
		{
			name:     "No Sub",
			value:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3MzQ1MzUxNzU3fQ.IeEeaFiGAD0LVAEEUc6hf1GgY9WdMxh8wPigpPkxfos",
			key:      []byte("1"),
			isError:  true,
			typeTime: &utility.TimesProd{},
		},
		{
			name:     "Error type valid",
			value:    "eyJhbGciOiJIUzM4NCIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJHZW5hIiwiZXhwIjoxNzM0NTM1MTc1N30.qfxVmSnUwo45HaEV6-R1FDccwNOPeyWzC18vpIy1ka7TWCX242PXKsXGSabwaG9f",
			key:      []byte("1"),
			isError:  true,
			typeTime: &utility.TimesProd{},
		},
		{
			name:     "Error password",
			value:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJHZW5hIiwiZXhwIjoxNzM0NTM1MTc1N30.Y1muPRFtLKkFN_pGQEAnIcyCJ6k5uLaHdk3ad0tpGNU",
			key:      []byte("1"),
			isError:  true,
			typeTime: &utility.TimesProd{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			jwt := token.NewJwtToken(c.key, c.typeTime)
			ans, err := jwt.Check(context.Background(), c.value)
			if c.isError {
				if err == nil {
					t.Fatal("Need error")
				}
				return
			}
			if err != nil {
				t.Fatal("Exist Error")
			}
			if ans != c.idResp {
				t.Fatal("Uncorrect result")
			}
		})
	}
}
